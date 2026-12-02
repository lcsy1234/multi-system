package consts

import "github.com/gogf/gf/v2/errors/gcode"

// 业务码统一登记在本文件：前三位模块码 + 后三位操作位（rules/02-api-validation.md §7.3）。
// 内置码（0 / 200 / 401 / 403 / 404 / 422 / -1）定义在 utility/errcode，见 §7.1；
// 业务代码用 gerror.NewCodef(consts.CodeXxx, ...) 构造，不写裸整数。
const (
	// ModuleDemo 演示域：demo 接口的业务规则失败（9xx 段，见 02 §7.3）。
	ModuleDemo = 900
)

var (
	// CodeDemoNameDuplicated 名称重复：同名演示数据已存在。
	CodeDemoNameDuplicated = gcode.New(900010, "名称已存在", nil)

	// CodeDemoVersionConflict 乐观锁冲突：记录已被其他人修改。
	CodeDemoVersionConflict = gcode.New(900020, "数据已被修改，请刷新后重试", nil)

	// CodeDemoBizKeyOccupied 幂等键被已删除记录占用：软删记录仍保留 biz_key，
	// 再次使用同一键不会复用已删除数据，调用方应换新键。
	CodeDemoBizKeyOccupied = gcode.New(900030, "幂等键已被已删除的记录占用，请使用新键", nil)

	// CodeDemoItemUnavailable 记录不存在或已删除：更新已删除记录时返回。
	CodeDemoItemUnavailable = gcode.New(900040, "记录不存在或已删除", nil)
)
