package app

import (
	"sort"

	"github.com/drahil/ink/internal/ui"
)

func (m *Model) OpenFileByPath(path string) {
	relativePath, err := m.project.RelativePath(path)
	if err != nil {
		m.status = "outside project: " + path
		return
	}

	if relativePath == m.editor.Path {
		m.focused = PaneEditor
		m.cursorVisible = true
		return
	}

	pane, ok := m.allOpenedFiles[relativePath]
	if ok {
		delete(m.allOpenedFiles, relativePath)
	} else {
		content, err := m.project.ReadFile(relativePath)
		if err != nil {
			m.status = "could not open: " + path
			return
		}
		pane = ui.NewEditorPane()
		pane.OpenContent(relativePath, content)
	}

	if m.editor.Path != "" {
		m.allOpenedFiles[m.editor.Path] = m.editor
	}
	m.editor = pane
	m.focused = PaneEditor
	m.cursorVisible = true
	m.status = m.editorCursorStatus()
}

func (m *Model) closeCurrentFile() {
	closed := m.editor.Path
	if closed == "" {
		closed = "untitled"
	}

	if len(m.allOpenedFiles) == 0 {
		m.editor = ui.NewEditorPane()
		m.focused = PaneFiles
		m.status = "closed " + closed
		return
	}

	paths := make([]string, 0, len(m.allOpenedFiles))
	for path := range m.allOpenedFiles {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	next := paths[0]
	m.editor = m.allOpenedFiles[next]
	delete(m.allOpenedFiles, next)
	m.focused = PaneEditor
	m.cursorVisible = true
	m.status = "closed " + closed
}
