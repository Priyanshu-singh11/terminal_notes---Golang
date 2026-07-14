package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	newFileInput           textinput.Model
	createInputFileVisible bool
	currentFile            *os.File
	textarea               textarea.Model
	list                   list.Model
	showingList            bool
	popupVisible           bool
	popupMessage           string
}

var (
	vaultDir string
	docStyle = lipgloss.NewStyle().Margin(1, 2)
)

type item struct {
	title       string
	description string
}
type hidePopupMsg struct{}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.description }
func (i item) FilterValue() string { return i.title }

func (m model) Init() tea.Cmd {
	return nil
}

func init() {
	userHomeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Error getting from home directory", err)
	}
	vaultDir = fmt.Sprintf("%s/.terminal-notes", userHomeDir)
}

func hidePopupCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg {
		return hidePopupMsg{}
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case hidePopupMsg:
		m.popupVisible = false
		return m, nil
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-5)
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "ctrl+n":
			m.createInputFileVisible = true
			return m, nil

		case "ctrl+l":
			m.showingList = true
			return m, nil

		case "enter":
			// it means that it check file open or not. if file not open then its value is nil
			// if file open it is not equal to nil
			//Suppose that you already open a file and you just enter then it create a new file so it is not good
			if m.currentFile != nil {
				return m, nil
			}
			if m.showingList {
				item, ok := m.list.SelectedItem().(item)
				if ok {
					filePath := fmt.Sprintf("%s/%s", vaultDir, item.title)
					content, err := os.ReadFile(filePath)
					if err != nil {
						fmt.Printf("error in reading file : %v", err)
						return m, nil
					}
					f, err := os.OpenFile(filePath, os.O_RDWR, 0644)
					if err != nil {
						fmt.Printf("error in reading file : %v", err)
						return m, nil
					}
					m.currentFile = f
					m.showingList = false
					m.textarea.SetValue(string(content))
				}
				return m, nil

			}
			fileName := m.newFileInput.Value()
			if fileName != "" {
				filePath := fmt.Sprintf("%s/%s.md", vaultDir, fileName)
				if _, err := os.Stat(filePath); err == nil {
					//it means that file exist {it return nil==err}
					return m, nil
				}
				f, err := os.Create(filePath)
				if err != nil {
					log.Fatalf("%v", err)
				}
				m.currentFile = f
				m.createInputFileVisible = false
				m.newFileInput.SetValue("")

			}
			return m, nil

		case "ctrl+s":

			//it means that file is not open so he dont save file
			if m.currentFile == nil {
				return m, nil
			}
			if err := m.currentFile.Truncate(0); err != nil {
				fmt.Println("cannot save your TODOfile")
				return m, nil
			}
			if _, err := m.currentFile.Seek(0, 0); err != nil {
				fmt.Println("cannot save your TODOfile")
				return m, nil
			}
			if _, err := m.currentFile.WriteString(m.textarea.Value()); err != nil {
				fmt.Println("cannot save your TODOfile")
				return m, nil
			}
			if err := m.currentFile.Close(); err != nil {
				fmt.Println("cannot save you file")
				return m, nil
			}
			m.currentFile = nil
			m.textarea.SetValue("")
			m.list.SetItems(listFiles())
			return m, nil

		case "esc":
			if m.createInputFileVisible {
				m.createInputFileVisible = false
			}
			if m.currentFile != nil {
				m.currentFile = nil
				m.textarea.SetValue("")
			}
			if m.showingList {
				if m.list.FilterState() == list.Filtering {
					break
				}
				m.showingList = false
			}

			return m, nil

		case "ctrl+d":
			if !m.showingList {
				return m, nil
			}

			selected, ok := m.list.SelectedItem().(item)
			if !ok {
				return m, nil
			}
			filePath := fmt.Sprintf("%s/%s", vaultDir, selected.title)
			err := os.Remove(filePath)
			if err != nil {
				fmt.Println("Error deleting file:", err)
				return m, nil

			}
			items := listFiles()
			m.list.SetItems(items)
			m.popupVisible = true
			m.popupMessage = "Note deleted"
			//m.showingList = false
			return m, hidePopupCmd()
		}

	}

	if m.createInputFileVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}
	if m.currentFile != nil {
		m.textarea, cmd = m.textarea.Update(msg)
	}
	if m.showingList {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd

}

func (m model) View() string {
	welcome := AppStyles.Header.Render("WELCOME TO TODO APP")
	help := "ctrl + N : New file   ctrl + L : List  Esc : back  ctrl + Q : quit"
	view := ""
	if m.createInputFileVisible {
		view = AppStyles.Input.Render(m.newFileInput.View())
	}
	if m.currentFile != nil {
		view = AppStyles.Textarea.Render(m.textarea.View())
	}
	if m.showingList {
		view = m.list.View()
	}
	if m.popupVisible {
		view += "\n\n" + AppStyles.Popup.Render(m.popupMessage)
	}
	return fmt.Sprintf("\n %s \n\n%s \n\n %s", welcome, view, help)
}

func initializeMode() model {

	//create a file
	err := os.MkdirAll(vaultDir, 0700)
	if err != nil {
		fmt.Println("Error:", err)
	}

	//create a todo synatx {input field}
	ti := textinput.New()
	ti.Placeholder = "Create a todo file"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 30

	// creare a textare field

	ta := textarea.New()

	ta.Placeholder = "Write your notes..."
	ta.Prompt = ""
	ta.CharLimit = 5000
	ta.SetWidth(70)
	ta.SetHeight(20)
	ta.Focus()
	ta.ShowLineNumbers = false

	//list
	noteList := listFiles()
	finalList := list.New(noteList, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "Your all notes "
	finalList.Styles.Title = AppStyles.ListTitle
	return model{
		newFileInput:           ti,
		textarea:               ta,
		createInputFileVisible: false,
		list:                   finalList,
	}
}

func main() {
	p := tea.NewProgram(
		initializeMode(),
		tea.WithAltScreen(),
	)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func listFiles() []list.Item {
	items := make([]list.Item, 0)
	entries, err := os.ReadDir(vaultDir)
	if err != nil {
		log.Fatalf("Error reading %q: %v", vaultDir, err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}
			modTime := info.ModTime().Format("02-01-2006 15:04")
			items = append(items, item{
				title:       entry.Name(),
				description: fmt.Sprintf("Mdoified %s", modTime),
			})
		}
	}
	return items
}
