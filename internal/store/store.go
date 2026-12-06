package store

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/ynidal/gotask/internal/task"
)

type StoreHandler struct {
	requiresList		bool
	acceptsInputList	bool
	executeFunc 		func(args []string, taskList *task.TaskList) error	
}

var commandsMap = map[string]StoreHandler{
	"add": {false, true, addTask},
	"remove": {true, true, removeTask},
	"list": {false, false, listTask},
	"done": {true, true, markTaskDone},
	"open": {true, true, markTaskOpen},
	"rename": {true, false, renameTask},
}

type TaskStore struct {
	Path string
}

var (
	ErrMissingArgument = errors.New("Missing argument")
	ErrOperationOnEmptyList = errors.New("Operation on empty list is not allowed")
	ErrUnknownOperation = errors.New("Unknown operation")
)

func ErrInvalidID(id int) error {
	return fmt.Errorf("Not a valid ID %q", id)
}

func ErrInvalidTitle(title string) error {
	return fmt.Errorf("Invalid title %q", title)
}


func (store TaskStore) load() (task.TaskList, error) {
	var taskList task.TaskList
	data, err := os.ReadFile(store.Path)
	if errors.Is(err, os.ErrNotExist) {
		return taskList, nil
	}
	if err != nil {
		return taskList, fmt.Errorf("Failed while loading %s: %w", store.Path, err)
	}
	if len(data) == 0 {
		return taskList, nil
	}
	if err := json.Unmarshal(data, &taskList); err != nil {
		return taskList, fmt.Errorf("Failed while parsing %s: %w", store.Path, err)
	}
	return taskList, nil
}

func (store TaskStore) save(taskList task.TaskList) error {
	data, err := json.MarshalIndent(taskList, "", " ")
	if err != nil {
		return fmt.Errorf("Failed while saving %s: %w", store.Path, err)
	}
	if err := os.MkdirAll(filepath.Dir(store.Path), 0o755); err != nil {
		return err
	}
	tmpPath := store.Path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpPath, store.Path)
}


func (store TaskStore) ExecuteCommand(args []string) error {
	cmd, rest := args[0], args[1:]
	taskList, err := store.load()
	if err != nil {
		return err
	}
	handler, ok := commandsMap[cmd]
	if !ok {
		return ErrUnknownOperation
	}
	if handler.requiresList && taskList.IsEmpty() {
		return ErrOperationOnEmptyList
	}
	err = handler.executeFunc(rest, &taskList)
	if err != nil && !handler.acceptsInputList {
		return err
	}
	if err := store.save(taskList); err != nil {
		return err
	}
	return err
}

func parseFlagSet(flagSet *flag.FlagSet, args []string) error {
	err := flagSet.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp){
			return nil
		}
		return err
	}
	return nil
}

func mapByTaskId(idsList []string, taskMethod func(int) error) error {
	var errorList []error
	if len(idsList) == 0 {
		return ErrMissingArgument
	}
	for _, id := range idsList {
		numericId, toIntegerErr := toInteger(id)
		taskErr := taskMethod(numericId)
		errorList = append(errorList, toIntegerErr, taskErr)
	}
	errorList = toUniqueList(errorList)
	return errors.Join(errorList...)
}

func toTitle(title string) string {
	return strings.TrimSpace(title)
}

func toInteger(val string) (int, error) {
	numericId, err := strconv.Atoi(val)
	if err != nil || numericId < 0 {
		return -1, ErrInvalidID(numericId)
	}
	return numericId, nil
}

func isDigit(val string) bool {
	_, err := strconv.Atoi(val)
	return err == nil
}

func toUniqueList[T comparable](items []T) []T {
	seen := make(map[T]struct{}, len(items))
	result := make([]T, len(items))
	for _, item := range items {
		if _, ok := seen[item]; !ok {
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}
	return result
}

func addTask(args []string, taskList *task.TaskList) error {
	var errorList []error
	flagSet := flag.NewFlagSet("add", flag.ContinueOnError)
	if err := parseFlagSet(flagSet, args); err != nil {
		return err
	}
	for _, title := range flagSet.Args() {
		taskTitle := toTitle(title)
		if taskTitle == "" || isDigit(taskTitle) {
			return ErrInvalidTitle(taskTitle)
		}
		err := taskList.Add(taskTitle)
		if err != nil {
			fmt.Printf("Failed to add %s: %q\n", taskTitle, err)
		}
		errorList = append(errorList, err)
	}
	errorList = toUniqueList(errorList)
	return errors.Join(errorList...)
}

func removeTask(args []string, taskList *task.TaskList) error {
	flagSet := flag.NewFlagSet("remove", flag.ContinueOnError)
	all := flagSet.Bool("all", false, "remove all tasks")
	completedOnly := flagSet.Bool("done", false, "remove only completed tasks")
	if err := parseFlagSet(flagSet, args); err != nil {
		return err
	}
	if *completedOnly {
		taskList.ClearCompleted()
		return nil
	}
	if *all {
		taskList.Clear()
		return nil
	}
	return mapByTaskId(flagSet.Args(), taskList.Remove)
}

func listTask(args []string, taskList *task.TaskList) error {
	flagSet := flag.NewFlagSet("list", flag.ContinueOnError)
	all := flagSet.Bool("all", false, "include complete task")
	if err := parseFlagSet(flagSet, args); err != nil {
		return err
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSTATUS\tCREATED\tTITLE")
	count := 0
	for _, t := range taskList.Tasks {
		if t.Completed && !*all {
			continue
		}
		status := "[ ]"
		if t.Completed {
			status = "[x]"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\n", t.ID, status, t.CreatedAt.Format("2006-01-02"), t.Title)
		count++
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if count == 0 {
		fmt.Fprintln(tw, "no tasks available")
	}
	return nil
}

func markTaskDone(args []string, taskList *task.TaskList) error {
	flagSet := flag.NewFlagSet("done", flag.ContinueOnError)
	if err := parseFlagSet(flagSet, args); err != nil {
		return err
	}
	return mapByTaskId(flagSet.Args(), taskList.MarkComplete)
}

func markTaskOpen(args []string, taskList *task.TaskList) error {
	flagSet := flag.NewFlagSet("reopen", flag.ContinueOnError)
	if err := parseFlagSet(flagSet, args); err != nil {
		return err
	}
	return mapByTaskId(flagSet.Args(), taskList.MarkOpen)
}

func renameTask(args []string, taskList *task.TaskList) error {
	flagSet := flag.NewFlagSet("rename", flag.ContinueOnError)
	newTitlePtr := flagSet.String("title", "", "Task new title")
	idPtr := flagSet.String("id", "", "Task id")
	if err := parseFlagSet(flagSet, args); err != nil {
		return err
	}
	newTitle := strings.TrimSpace(*newTitlePtr)
	if len(newTitle) == 0 {
		return ErrInvalidTitle(newTitle)
	}
	id, err := toInteger(*idPtr)
	if err != nil {
		return ErrInvalidID(id)
	}
	return taskList.Rename(id, newTitle)
}
