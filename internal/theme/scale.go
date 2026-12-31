package theme

// Named type scale. UI sizes sit below the 17px document body.
const (
	SizeCaption float32 = 12 // shortcuts, captions
	SizeUI      float32 = 13 // file list, outline, menus
	SizePanel   float32 = 14 // panel titles
	SizeDialog  float32 = 15 // dialog titles
	SizeBody    float32 = 17
	SizeStat    float32 = 16

	SizeH1 float32 = SizeBody * 2.05
	SizeH2 float32 = SizeBody * 1.42
	SizeH3 float32 = SizeBody * 1.15
	SizeH4 float32 = SizeBody
	SizeH5 float32 = SizeBody
	SizeH6 float32 = SizeBody
)

const (
	Measure     float32 = 40
	WideMeasure float32 = 52
	Autospace   float32 = 0.2
)
