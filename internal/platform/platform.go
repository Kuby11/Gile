// Package platform says what the app needs of an operating system. Each system
// has a folder here with its name, and the rest of the app only knows the System
// interface.
//
// The system in the linux folder embeds the portable one. To support it better,
// give it methods of its own: the windows folder shows what each is for. The
// current folder picks the system the app is built for.
package platform

import (
	"io/fs"
	"time"
)

// System is what the app needs of an operating system. A method for something
// the system cannot do returns errors.ErrUnsupported.
type System interface {
	Info() Info

	FileSystem
	Cleanup
	FileActions
	Admin
	Scheduler
}

// Info has the words of a system, and what it can do. The window leaves out the
// buttons for what it cannot.
type Info struct {
	Name        string // "Windows"
	FileManager string // "Explorer"
	Trash       string // "Recycle Bin"

	CanCut            bool
	CanShowProperties bool
	CanStartAsAdmin   bool
	CanSchedule       bool
}

type FileSystem interface {
	Drives() []Drive

	// IsLink reports whether a file or folder only leads to another one.
	IsLink(info fs.FileInfo) bool

	// SizeOnDisk is 0 for a file that is only in the cloud.
	SizeOnDisk(info fs.FileInfo) int64

	// LastUsed returns the latest date the system knows of a file.
	LastUsed(info fs.FileInfo) time.Time

	// SystemNames are the files and folders at the top of a drive that must
	// never be deleted, in lower case.
	SystemNames() []string

	// ProgramFolders are other folders, anywhere, whose files programs need
	// however old they are, in lower case.
	ProgramFolders() []string
}

// Drive is a place that can be scanned as a whole, such as C:\.
type Drive struct {
	Path  string
	Total int64 // 0 if it is not known
	Free  int64
}

func (d Drive) Used() int64 {
	return d.Total - d.Free
}

// Cleanup says where the system and its programs keep what can be cleaned. The
// folders do not have to exist: the app shows only those that do.
type Cleanup interface {
	Browsers() []Browser
	Caches() []Cache

	TrashContents() (Contents, error)
	EmptyTrash() error
}

// Engine is what a browser is made with. It decides the names of the files in
// a profile, which are the same on all systems.
type Engine int

const (
	Chromium Engine = iota
	Firefox
)

// Browser is where a browser keeps the profiles of its users. Some systems have
// one folder for caches, and another for data such as cookies. Both can be
// patterns for filepath.Glob.
type Browser struct {
	Name        string
	Engine      Engine
	CacheFolder string
	DataFolder  string
}

// CacheGroup is a heading in the list of caches.
type CacheGroup string

const (
	SystemCaches      CacheGroup = "System"
	ApplicationCaches CacheGroup = "Applications"
)

// Cache is a set of folders to clean, given as patterns for filepath.Glob.
type Cache struct {
	Group       CacheGroup
	Name        string // unique, as the settings know a cache by it
	Description string
	NeedsAdmin  bool
	Folders     []string

	// ChromiumProfiles are the folders of apps built on Chromium. The app
	// knows which folders in them are caches.
	ChromiumProfiles []string
}

type Contents struct {
	Items int // a deleted folder counts as one
	Bytes int64
}

type FileActions interface {
	// CutFile puts a file on the clipboard, to be moved by pasting it.
	CutFile(path string) error

	// ShowProperties must be called on the UI thread.
	ShowProperties(path string) error
}

type Admin interface {
	IsAdmin() bool

	// StartAsAdmin starts a second app with the rights of an administrator. It
	// returns an error if the user refuses.
	StartAsAdmin() error
}

// Scheduler has the system start a program, also while the app is closed. It
// keeps a single task: a new one replaces the one before.
type Scheduler interface {
	Schedule(task Task) error
	Unschedule() error
}

type Task struct {
	Program  string
	Argument string
	Weekday  string // in English, or "" for every day
	Time     string // as 15:04
}
