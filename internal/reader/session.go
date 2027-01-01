package reader

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"mdreader/internal/doc"
)

type Mode uint8

const (
	ModeRead Mode = iota
	ModeSource
	ModeEdit
)

type phase uint8

const (
	phaseShow phase = iota
	phaseLeave
	phaseConflict
	phaseCompare
	phaseRecover
)

type leaveAct uint8

const (
	leaveNone leaveAct = iota
	leaveOpen
	leaveBack
	leaveForward
	leaveFollow
	leaveNew
	leaveClose
	leaveFolder
)

type draft struct {
	Path     string `json:"path"`
	Source   string `json:"source"`
	Encoding string `json:"encoding"`
	BOM      bool   `json:"bom"`
}

type editSession struct {
	mode         Mode
	beforeSource Mode
	// prefer is the mode the reader chose, which documents open in.
	prefer Mode
	// touched tells editing from a page that was only opened.
	touched  bool
	phase    phase
	untitled bool

	st       *editor.State
	live     *livePreviewState
	liveImgs *liveImageCache
	disk     doc.Disk
	saved    string
	ownHash  [32]byte
	diskRaw  [32]byte

	pending   func()
	leave     leaveAct
	leavePath string
	leaveKeep bool
	leaveHref string

	drafts       []draft
	draft        draft
	diskText     string
	diskGone     bool
	diskGoneKept bool
	extraBind    []editor.Binding
	extraCmd     []Command
	previewSrc   string
	previewGen   int
	focusEdit    bool
	allowClose   bool
	autosave     bool
	encErr       string
	pickSaveAs   func() (string, bool)

	tick          *ui.Signal[int]
	pane          *ui.Signal[int]
	preview       *ui.Signal[int]
	promptOpen    *ui.Signal[bool]
	conflictOpen  *ui.Signal[bool]
	compareOpen   *ui.Signal[bool]
	recoverOpen   *ui.Signal[bool]
	previewScroll *ui.ScrollState
	edView        ui.Element
	layer         ui.Element
	settle        int
	// ctx is the context the editor was made in, for work after an event.
	ctx *ui.Context
	// heads are the offsets of the headings by anchor.
	heads map[string]int
	pageW float32
}

func (m Mode) editing() bool {
	return m == ModeEdit
}

func (m Mode) showsEditor() bool {
	return m == ModeSource || m == ModeEdit
}

func (m Mode) String() string {
	switch m {
	case ModeSource:
		return "source"
	case ModeEdit:
		return "edit"
	default:
		return "read"
	}
}
