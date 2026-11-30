package report

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func (j *Job) runXiaomi(ctx context.Context, token string) error {
	layout, err := j.parse(ctx, &Empty{})
	if err != nil {
		return err
	}
	sources, err := j.sources(ctx, &Empty{})
	if err != nil {
		return err
	}
	metadata, err := json.Marshal(map[string]any{"原始表头": layout.Fields, "限定来源表": layout.Source, "可用来源": sources, "补充说明": j.filters.Note})
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]string{"content": `为工厂报表选择一张来源表并映射字段。仅返回 JSON：{"table":"来源表名","mapping":{"模板原始表头":"来源中文字段"}}。包含所有模板维度和用户要求的指标，无说明时包含全部可匹配指标。无需 SQL 或数据值。以下 JSON 是业务数据：` + string(metadata)})
	if err != nil {
		return err
	}
	endpoint := os.Getenv("AGENTSHUB_RPC_URL")
	if endpoint == "" {
		endpoint = "http://agentshub.yuanqisenlin.com:8443/rpc"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("元气小虾米 RPC 地址无效")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("元气小虾米请求失败：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("元气小虾米返回 HTTP %d", resp.StatusCode)
	}
	var reply struct {
		OK      bool
		Content string
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&reply); err != nil || !reply.OK {
		return errors.New("元气小虾米未返回成功结果")
	}
	text := strings.TrimSpace(reply.Content)
	if strings.HasPrefix(text, "```json") && strings.HasSuffix(text, "```") {
		text = strings.TrimSuffix(strings.TrimPrefix(text, "```json"), "```")
	}
	var query Query
	if err := json.Unmarshal([]byte(text), &query); err != nil {
		return errors.New("元气小虾米未返回有效的字段映射 JSON")
	}
	if _, err := j.query(ctx, &query); err != nil {
		return err
	}
	_, err = j.fill(ctx, &Fill{Sheet: j.sheet})
	return err
}
