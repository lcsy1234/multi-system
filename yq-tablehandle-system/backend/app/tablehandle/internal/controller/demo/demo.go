package demo

import (
	"context"
	"strings"

	"github.com/gogf/gf/contrib/rpc/grpcx/v2"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "multi-system/yq-tablehandle-system/backend/app/tablehandle/api/demo/v1"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/model"
	"multi-system/yq-tablehandle-system/backend/app/tablehandle/internal/service"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

type Controller struct {
	v1.UnimplementedDemoServiceServer
}

func Register(s *grpcx.GrpcServer) {
	v1.RegisterDemoServiceServer(s.Server, &Controller{})
}

// ListDemoItems returns the newest demo items first.
func (c *Controller) ListDemoItems(ctx context.Context, req *v1.ListDemoItemsRequest) (*v1.ListDemoItemsResponse, error) {
	glog.Infof(ctx, "controller demo: ListDemoItems limit=%d", req.GetLimit())
	limit, err := normalizeListLimit(int(req.GetLimit()))
	if err != nil {
		return nil, err
	}

	filter := model.DemoItemFilter{
		Name:   req.GetName(),
		Remark: req.GetRemark(),
		IdFrom: req.GetIdFrom(),
	}
	items, err := service.Demo().ListItems(ctx, filter, limit)
	if err != nil {
		return nil, grpcError(ctx, "grpc list demo items", err)
	}
	return &v1.ListDemoItemsResponse{Items: toProtoDemoItems(items)}, nil
}

func normalizeListLimit(limit int) (int, error) {
	if limit < 0 || limit > maxListLimit {
		return 0, status.Errorf(codes.InvalidArgument, "limit must be between 0 and %d", maxListLimit)
	}
	if limit == 0 {
		return defaultListLimit, nil
	}
	return limit, nil
}

// CreateDemoItem inserts a demo item and returns its id.
func (c *Controller) CreateDemoItem(
	ctx context.Context,
	req *v1.CreateDemoItemRequest,
) (*v1.CreateDemoItemResponse, error) {
	glog.Infof(ctx, "controller demo: CreateDemoItem bizKey=%s", req.GetBizKey())
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	id, err := service.Demo().CreateItem(ctx, model.DemoItemCreateInput{
		Name:   name,
		Remark: req.GetRemark(),
		BizKey: req.GetBizKey(),
	})
	if err != nil {
		return nil, grpcError(ctx, "grpc create demo item", err)
	}
	return &v1.CreateDemoItemResponse{Id: id}, nil
}

// UpdateDemoItem mirrors POST /demo/items/update: optimistic locking and the
// same business codes as the HTTP endpoint.
func (c *Controller) UpdateDemoItem(ctx context.Context, req *v1.UpdateDemoItemRequest) (*v1.UpdateDemoItemResponse, error) {
	glog.Infof(ctx, "controller demo: UpdateDemoItem id=%d", req.GetId())
	name, err := validateUpdate(req)
	if err != nil {
		return nil, err
	}
	err = service.Demo().UpdateItem(ctx, model.DemoItemUpdateInput{
		Id:      req.GetId(),
		Name:    name,
		Remark:  req.GetRemark(),
		Version: int(req.GetVersion()),
	})
	if err != nil {
		return nil, grpcError(ctx, "grpc update demo item", err)
	}
	return &v1.UpdateDemoItemResponse{Id: req.GetId(), Version: req.GetVersion() + 1}, nil
}

func validateUpdate(req *v1.UpdateDemoItemRequest) (string, error) {
	if req.GetId() <= 0 {
		return "", status.Error(codes.InvalidArgument, "id is required")
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return "", status.Error(codes.InvalidArgument, "name is required")
	}
	if req.GetVersion() < 0 {
		return "", status.Error(codes.InvalidArgument, "version must be >= 0")
	}
	return name, nil
}

// grpcError maps business codes to FailedPrecondition with the same message as
// HTTP; anything else is logged and returned as a stable Internal error.
func grpcError(ctx context.Context, action string, err error) error {
	if code := gerror.Code(err).Code(); code >= 100000 && code <= 999999 {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	glog.Errorf(ctx, "%s: %v", action, err)
	return status.Error(codes.Internal, "internal error")
}
