package service

import "errors"

var (
	ErrBookNotFound    = errors.New("图书不存在")
	ErrNoStock         = errors.New("图书库存不足")
	ErrBookExists      = errors.New("该 ISBN 对应的图书已存在")
	ErrEmptyTitle      = errors.New("书名不能为空")
	ErrEmptyAuthor     = errors.New("作者不能为空")
	ErrEmptyISBN       = errors.New("ISBN 不能为空")
	ErrInvalidTotal    = errors.New("图书总数必须大于零")
	ErrBelowBorrowed   = errors.New("图书总数不能少于已借出的数量")
	ErrBookNotReturned = errors.New("图书尚未全部归还，无法删除")
	ErrDeleteConflict  = errors.New("图书已被删除或库存已变化，请刷新后重试")
	ErrInvalidStock    = errors.New("数据库中的图书库存数据异常")
	ErrBookStatus      = errors.New("图书状态只能是 0 或 1")
)
