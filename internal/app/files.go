package app

import "github.com/drahil/ink/internal/ui"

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
