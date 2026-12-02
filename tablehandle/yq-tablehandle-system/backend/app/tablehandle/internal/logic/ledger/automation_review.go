package ledger

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/consts"
)

type AutomationReview struct {
	Revision    int        `json:"revision"`
	Version     int        `json:"version"`
	State       string     `json:"state"`
	Workbook    []byte     `json:"workbook,omitempty"`
	Reason      string     `json:"reason,omitempty"`
	Actor       string     `json:"actor,omitempty"`
	ConfirmedAt *time.Time `json:"confirmedAt,omitempty"`
}

type AutomationReviewChange struct {
	Revision  int
	Version   int
	Workbook  []byte
	Confirm   bool
	Amendment string
}

type reviewQueries interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (s Store) AutomationReview(ctx context.Context, factories []string, jobID, groupKey string, revision int) (AutomationReview, error) {
	glog.Infof(ctx, "读取自动报表核对版本")
	result, err := s.AuthorizedAutomationResult(ctx, factories, jobID, groupKey)
	if err != nil {
		return AutomationReview{}, err
	}
	if !result.HasWorkbook {
		return AutomationReview{}, sql.ErrNoRows
	}
	return automationReviewFor(ctx, s.DB, jobID, groupKey, revision)
}

func automationReviewFor(ctx context.Context, db reviewQueries, jobID, groupKey string, revision int) (AutomationReview, error) {
	var review AutomationReview
	where := "job_code=$1 AND group_key=$2 AND is_deleted=false"
	args := []any{jobID, groupKey}
	if revision > 0 {
		where += " AND revision=$3"
		args = append(args, revision)
	}
	err := db.QueryRowContext(ctx, `SELECT revision,version,state,workbook,reason,confirmed_name,confirmed_at
		FROM auto_review WHERE `+where+" ORDER BY revision DESC LIMIT 1", args...).
		Scan(&review.Revision, &review.Version, &review.State, &review.Workbook, &review.Reason, &review.Actor, &review.ConfirmedAt)
	if !errors.Is(err, sql.ErrNoRows) || revision > 1 {
		return review, err
	}
	review = AutomationReview{Revision: 1, State: consts.ReportItemReview}
	err = db.QueryRowContext(ctx, `SELECT workbook FROM auto_item
		WHERE job_code=$1 AND group_key=$2 AND is_deleted=false AND workbook IS NOT NULL`,
		jobID, groupKey).Scan(&review.Workbook)
	return review, err
}

func (s Store) ChangeAutomationReview(ctx context.Context, factories []string, jobID, groupKey, actor string, input AutomationReviewChange) (AutomationReview, error) {
	glog.Infof(ctx, "变更自动报表核对版本")
	input.Amendment = strings.TrimSpace(input.Amendment)
	if actor == "" || input.Revision < 1 || input.Version < 0 || len(input.Amendment) > 1024 {
		return AutomationReview{}, gerror.NewCode(gcode.CodeInvalidParameter, "核对版本或订正说明无效")
	}
	if len(factories) == 0 {
		return AutomationReview{}, sql.ErrNoRows
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return AutomationReview{}, err
	}
	defer tx.Rollback()
	scope, args := automationResultScope(factories)
	scope, args = automationResultKey(scope, args, jobID, groupKey)
	locked, err := tx.ExecContext(ctx, `UPDATE auto_item AS i SET updated_at=CURRENT_TIMESTAMP
		WHERE i.is_deleted=false AND i.workbook IS NOT NULL`+scope, args...)
	if err = requireScheduleChange(locked, err); errors.Is(err, Conflict) {
		return AutomationReview{}, sql.ErrNoRows
	} else if err != nil {
		return AutomationReview{}, err
	}
	review, err := automationReviewFor(ctx, tx, jobID, groupKey, 0)
	if err != nil {
		return AutomationReview{}, err
	}
	if review.Revision != input.Revision || review.Version != input.Version {
		return AutomationReview{}, Conflict
	}
	if err := applyReviewChange(&review, input, actor); err != nil {
		return AutomationReview{}, err
	}
	if err := saveReview(ctx, tx, jobID, groupKey, actor, review); err != nil {
		return AutomationReview{}, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE auto_item SET state=$1,updated_name=$2 WHERE job_code=$3 AND group_key=$4`, review.State, actor, jobID, groupKey)
	if err != nil {
		return AutomationReview{}, err
	}
	return review, tx.Commit()
}

func applyReviewChange(review *AutomationReview, input AutomationReviewChange, actor string) error {
	switch {
	case input.Amendment != "" && !input.Confirm && len(input.Workbook) == 0 && review.State == consts.ReportItemConfirmed:
		review.Revision++
		review.Version = 0
		review.State = consts.ReportItemReview
		review.Reason, review.Actor, review.ConfirmedAt = input.Amendment, "", nil
	case input.Confirm && input.Amendment == "" && len(input.Workbook) == 0 && review.State == consts.ReportItemReview:
		now := time.Now().UTC()
		review.State, review.Actor, review.ConfirmedAt = consts.ReportItemConfirmed, actor, &now
	case len(input.Workbook) != 0 && !input.Confirm && input.Amendment == "" && review.State == consts.ReportItemReview:
		review.Workbook = input.Workbook
	default:
		return Conflict
	}
	review.Version++
	return nil
}

func saveReview(ctx context.Context, tx *sql.Tx, jobID, groupKey, actor string, review AutomationReview) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO auto_review(job_code,group_key,revision,version,state,workbook,reason,
			confirmed_name,confirmed_at,created_name,updated_name) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		ON CONFLICT(job_code,group_key,revision) DO UPDATE SET version=excluded.version,state=excluded.state,workbook=excluded.workbook,
			confirmed_name=excluded.confirmed_name,confirmed_at=excluded.confirmed_at,updated_name=excluded.updated_name,updated_at=CURRENT_TIMESTAMP`,
		jobID, groupKey, review.Revision, review.Version, review.State, review.Workbook, review.Reason, review.Actor, review.ConfirmedAt, actor, actor)
	return err
}
