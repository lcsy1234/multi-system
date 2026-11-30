package dao

// 这个文件不测行为，只做「形状锁」：如果 `gf gen dao` 把 baseDao 冲掉，
// 下面任何一个方法引用都会编译失败，而不是等到运行时报 nil。
//
// 背景：自定义模板 hack/template/dao_index.tpl 在当前 gf CLI 下没生效，
// 生成物会退回默认形状（没有 One/List/Page）。这里用编译期引用把它钉住。
var (
	_ = DemoItem.Page
	_ = DemoItem.List
	_ = DemoItem.One
)
