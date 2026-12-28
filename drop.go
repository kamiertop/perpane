package main

import (
	"fmt"
	"os"
)

func (e *editor) drop(p *panel, paths []string) {
	if e.busy.Peek() {
		return
	}
	if marks := e.marks.Peek(); marks != nil {
		if len(marks) < 2 || !marks[p.ID] {
			e.message.Set("请先选中至少两块屏幕，再把图片拖到已选屏幕")
			return
		}
		p = e.span
	}
	if len(paths) != 1 {
		e.message.Set("请每次拖入一张图片")
		return
	}
	path := paths[0]
	e.work("正在读取图片…", func() (func(), error) {
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("请拖入普通图片文件")
		}
		f := photo(path)
		if f.Error != "" {
			return nil, fmt.Errorf("%s", f.Error)
		}
		return func() {
			e.editTarget(p).photo.Set(f)
		}, nil
	})
}
