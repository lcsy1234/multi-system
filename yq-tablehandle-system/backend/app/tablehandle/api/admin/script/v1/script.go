package v1

const OptimizePath = "/script-optimizations"

type OptimizeReq struct {
	Sample      string `json:"Sample" dc:"样本文本"`
	Instruction string `json:"Instruction" dc:"处理要求"`
	Actual      string `json:"Actual" dc:"当前结果"`
	Previous    string `json:"Previous" dc:"已有脚本"`
}
type OptimizeRes struct {
	Name string `json:"name" dc:"格式名称"`
	Code string `json:"code" dc:"解析函数"`
}
