### Roadmap: Building Your First Bubble Tea Application

This roadmap outlines the steps to create a simple to-do list application using Bubble Tea.

---

#### Phase 1: Setup and Foundation

- [ ] **1. Install Go:**
    - [ ] Download and install the latest version of Go from the [official Go website](https://golang.org/dl/).
    - [ ] Verify the installation by running `go version` in your terminal.
    - [ ] Set up your `GOPATH` and ensure your `$GOPATH/bin` directory is in your system's `PATH`.

- [ ] **2. Create a New Go Project:**
    - [ ] Create a new directory for your project (e.g., `mkdir my-bubbletea-app`).
    - [ ] Navigate into the directory (`cd my-bubbletea-app`).
    - [ ] Initialize a new Go module: `go mod init github.com/your-username/my-bubbletea-app`.

- [ ] **3. Install Bubble Tea:**
    - [ ] Add the Bubble Tea library as a dependency to your project: `go get github.com/charmbracelet/bubbletea`.

---

#### Phase 2: Understanding The Elm Architecture & Bubble Tea Concepts

- [ ] **1. Learn the Core Concepts:**
    - [ ] **Model:** Understand that the `Model` is the state of your application. It's a struct that holds all your data (e.g., the list of tasks, cursor position).
    - [ ] **View:** Learn that the `View()` method is responsible for rendering your UI. It takes the current model's state and returns a `string` to be displayed on the screen.
    - [ ] **Update:** Understand that the `Update()` method handles incoming events (like key presses) and updates the model's state accordingly. It returns the updated model and an optional command.
    - [ ] **Cmd (Command):** Grasp that a `Cmd` is a function that performs some I/O (like an HTTP request or a timer tick) and returns a `Msg` when it's done.
    - [ ] **Msg (Message):** Realize that a `Msg` is a value (often a struct) that signals that something has happened, triggering an `Update`.

---

#### Phase 3: Building the To-Do List Application

- [ ] **1. Define the Application State (The Model):**
    - [ ] Create a `main.go` file.
    - [ ] Define a `task` struct with fields like `title` (string) and `completed` (bool).
    - [ ] Define the main `model` struct. It should contain:
        - `tasks` (a slice of `task` structs).
        - `cursor` (an `int` to track which task is currently selected).
        - `input` (a string to hold the value of a new task being added).

- [ ] **2. Implement the `Init` Method:**
    - [ ] Create an `Init()` method for your model. This method is run once when the application starts.
    - [ ] For now, it can just return `nil` (no initial command needed).

- [ ] **3. Create the `View` Method:**
    - [ ] Implement the `View() model.Model` method.
    - [ ] In this method, iterate through your `model.tasks` slice.
    - [ ] Build a string to display the list. Use the `model.cursor` to highlight the currently selected task (e.g., `> [ ] Task 1`).
    - [ ] Add a text input field at the bottom to show the `model.input` for adding new tasks.

- [ ] **4. Implement the `Update` Method:**
    - [ ] Create the `Update(msg tea.Msg) (tea.Model, tea.Cmd)` method.
    - [ ] Use a `switch` statement on the `msg` type.
    - [ ] Handle `tea.KeyMsg` for user input:
        - [ ] **"q"** or **"ctrl+c"**: Quit the application by returning `tea.Quit`.
        - [ ] **"up"** or **"k"**: Decrement `model.cursor` (and check for bounds).
        - [ ] **"down"** or **"j"**: Increment `model.cursor` (and check for bounds).
        - [ ] **"enter"**: Add the new task from `model.input` to the `model.tasks` slice and clear the input field.
        - [ ] **"space"**: Toggle the `completed` status of the task at the current `model.cursor` position.
        - [ ] **"backspace"**: Remove the last character from `model.input`.
        - [ ] **Default**: For any other character key, append it to `model.input`.

- [ ] **5. Write the `main` Function:**
    - [ ] Create an initial `model` with some sample to-do items.
    - [ ] Create a new Bubble Tea program: `p := tea.NewProgram(initialModel)`.
    - [ ] Run the program: `if _, err := p.Run(); err != nil { ... }`.

---

#### Phase 4: Refinement and Polish

- [ ] **1. Add Styling with Lip Gloss:**
    - [ ] Install the `lipgloss` library: `go get github.com/charmbracelet/lipgloss`.
    - [ ] Create some styles (e.g., for selected items, completed items, and help text).
    - [ ] Apply these styles within your `View()` method to make the UI more visually appealing.

- [ ] **2. Implement a Help View:**
    - [ ] Add a help section at the bottom of the `View` to show keybindings (e.g., "j/k: move, space: toggle, q: quit").
    - [ ] Consider using the `github.com/charmbracelet/bubbles/help` component for a more advanced help view.

- [ ] **3. Add a "Delete Task" Feature:**
    - [ ] In your `Update` method, handle a key press (e.g., **"d"**).
    - [ ] When pressed, remove the task at the current `model.cursor` position from the `model.tasks` slice.

- [ ] **4. Handle Window Resizing:**
    - [ ] In your `Update` method, add a case for `tea.WindowSizeMsg`. This message is sent when the terminal is resized. You can use this to adjust your UI layout if needed.

- [ ] **5. Final Code Review:**
    - [ ] Clean up your code and add comments to explain the logic.
    - [ ] Ensure the application handles edge cases gracefully (e.g., an empty to-do list).
    - [ ] Run `go fmt ./...` and `go vet ./...` to format and check your code.