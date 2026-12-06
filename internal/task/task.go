package task

import (
	"cmp"
	"errors"
	"slices"
	"time"
)

var (
	ErrDuplicatedTask = errors.New("Task is already present")
	ErrTaskNotFoundError = errors.New("Task not found")
	ErrTaskAlreadyCompleted = errors.New("Task is already completed")
	ErrTaskAlreadyOpen = errors.New("Task is already open")
)

type Task struct {
	ID			int			`json:"id"`
	Title		string		`json:"title"`
	Completed	bool		`json:"completed"`
	CreatedAt	time.Time	`json:"created_at"`
	CompletedAt	time.Time	`json:"completed_at"`
	ReOpenedAt	time.Time	`json:"reopened_at"`
}

func newTask(id int, taskTitle string) *Task {
	return &Task{
		ID: id,
		Title: taskTitle,
		Completed: false,
		CreatedAt: time.Now(),
		CompletedAt: time.Time{},
		ReOpenedAt: time.Time{},
	}
}

func (task *Task) isEqual(otherTask Task) bool {
	return task.Title == otherTask.Title
}

type TaskList struct {
	NextID	int 	`json:"next_id"`
	Tasks	[]Task	`json:"tasks"`
}

func newTaskList(listSize int) *TaskList {
	return &TaskList{
		NextID: 0,
		Tasks: make([]Task, 0, listSize),
	}
}

func CollectListElements[T any](taskList TaskList, f func(Task) T) [] T {
	var elements []T
	for _, task := range taskList.Tasks {
		elements = append(elements, f(task))
	}
	return elements
}

func (taskList *TaskList) Len() int {
	return len(taskList.Tasks)
}

func (taskList *TaskList) IsEmpty() bool {
	return taskList.Len() == 0
}

func (taskList *TaskList) Map(f func(Task) Task) *TaskList {
	newList := newTaskList(0)
	for _, task := range taskList.Tasks {
		newList.Tasks = append(newList.Tasks, f(task))
	}
	return newList
}

func (taskList *TaskList) Filter(shouldKeep func(Task) bool) *TaskList {
	newList := newTaskList(0)
	for _, task := range taskList.Tasks {
		if shouldKeep(task) {
			newList.Tasks = append(newList.Tasks, task)
		}
	}
	return newList
}

func (taskList *TaskList) Add(taskTitle string) error {
	if taskList.has(func(t Task) bool {return t.Title == taskTitle}) {
		return ErrDuplicatedTask
	}
	lastID := taskList.LastID()
	taskList.NextID = lastID + 1
	newtask := newTask(taskList.NextID, taskTitle)
	if taskList.hasTask(*newtask){
		return ErrDuplicatedTask
	}
	taskList.Tasks = append(taskList.Tasks, *newtask)
	return nil
}

func (taskList *TaskList) Remove(id int) error {
	idx := slices.IndexFunc(taskList.Tasks, func(t Task) bool {return t.ID == id})
	if idx < 0 {
		return ErrTaskNotFoundError
	}
	taskList.Tasks = slices.Delete(taskList.Tasks, idx, idx + 1)
	return nil
}

func (taskList *TaskList) MarkComplete(id int) error {
	task := taskList.find(func(t Task) bool {return t.ID == id})
	if task != nil {
		if task.Completed {
			return ErrTaskAlreadyCompleted
		}
		task.CompletedAt = time.Now()
		task.Completed = true
		return nil
	}
	return ErrTaskNotFoundError
}

func (taskList *TaskList) Rename(id int, newTitle string) error {
	if taskList.has(func(t Task) bool {return t.Title == newTitle && t.ID != id}) {
		return ErrDuplicatedTask
	}
	task := taskList.find(func(t Task) bool {return t.ID == id})
	if task != nil {
		task.Title = newTitle
		return nil
	}
	return ErrTaskNotFoundError
}

func (taskList *TaskList) MarkOpen(id int) error {
	task := taskList.find(func(t Task) bool {return t.ID == id})
	if task != nil {
		if !task.Completed {
			return ErrTaskAlreadyOpen
		}
		task.CompletedAt = time.Time{}
		task.Completed = false
		task.ReOpenedAt = time.Now()
		return nil
	}
	return ErrTaskNotFoundError
}

func (taskList *TaskList) find(f func(Task) bool) *Task {
	for idx, task := range taskList.Tasks {
		if f(task) {
			return &taskList.Tasks[idx]
		}
	}
	return nil
}

func (taskList *TaskList) has(f func(Task) bool) bool {
	return taskList.find(f) != nil
}

func (taskList *TaskList) hasTask(otherTask Task) bool {
	if taskList.find(func(t Task) bool {return t.isEqual(otherTask)}) != nil {
		return true
	}
	return false
}

func (taskList *TaskList) LastID() int {
	if taskList.Len() == 0 {
		return 0
	}
	lasttask := slices.MaxFunc(taskList.Tasks, func(a, b Task) int {return cmp.Compare(a.ID, b.ID)})
	return lasttask.ID
}

func (taskList *TaskList) ClearCompleted() int {
	nonCompletedTasks := taskList.Filter(func(t Task) bool {return !t.Completed}).Tasks
	clearedCount := taskList.Len() - len(nonCompletedTasks)
	taskList.Clear()
	taskList.Tasks = nonCompletedTasks
	return clearedCount
}

func (taskList *TaskList) Clear() int {
	count := taskList.Len()
	clear(taskList.Tasks)
	taskList.Tasks = nil
	taskList.NextID = 0
	return count
}

