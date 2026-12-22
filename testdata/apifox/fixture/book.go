// 仅通过 Go 的 -overlay 选项加入本地测试，不参与正式构建。
package model

type Book struct {
	ID    uint
	Stock int
}
