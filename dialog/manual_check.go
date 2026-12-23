package dialog

import (
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"github.com/lxn/win"
)

// ShowManualCheckDialog 弹出手动检测结果确认对话框，点击“通过”返回 true，点击“失败”返回 false
func ShowManualCheckDialog(owner walk.Form) bool {
	var dlg *walk.Dialog
	var acceptPB, cancelPB *walk.PushButton

	passed := false
	fontFamily := "Microsoft YaHei"
	fontSize := 12

	Dialog{
		AssignTo:      &dlg,
		Title:         "手动检测",
		DefaultButton: &acceptPB,
		CancelButton:  &cancelPB,
		MinSize:       Size{Width: 320, Height: 160},
		Font:          Font{PointSize: fontSize, Family: fontFamily},
		Layout:        VBox{},
		OnSizeChanged: func() {
			screenWidth := int(win.GetSystemMetrics(win.SM_CXSCREEN))
			screenHeight := int(win.GetSystemMetrics(win.SM_CYSCREEN))
			bounds := dlg.Bounds()

			x := (screenWidth - bounds.Width) / 2
			y := (screenHeight - bounds.Height) / 2
			dlg.SetBounds(walk.Rectangle{X: x, Y: y, Width: bounds.Width, Height: bounds.Height})
		},
		Children: []Widget{
			TextLabel{
				Text:      "请确认设备手动检测结果：",
				Alignment: AlignHCenterVCenter,
				MinSize:   Size{Height: 40},
				Font:      Font{PointSize: fontSize, Family: fontFamily},
			},
			Composite{
				Layout: HBox{MarginsZero: false, Margins: Margins{Top: 20}, Alignment: AlignHCenterVCenter},
				Children: []Widget{
					PushButton{
						AssignTo:  &acceptPB,
						Text:      "通过",
						MinSize:   Size{Width: 100, Height: 35},
						OnClicked: func() {
							passed = true
							dlg.Accept()
						},
					},
					PushButton{
						AssignTo:  &cancelPB,
						Text:      "失败",
						MinSize:   Size{Width: 100, Height: 35},
						OnClicked: func() {
							passed = false
							dlg.Cancel()
						},
					},
				},
			},
		},
	}.Run(owner)

	return passed
}
