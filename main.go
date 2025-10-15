package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"
)

type TodoItem struct {
	Todo string `json:"todo"`
	Due string `json:"due,omitempty"`
}

type ParsedTodoItem struct {
	Todo string
	Due time.Time
}

var todoItem = flag.String("add", "Something worth doing", "Item to add to todo list.\n\t{\"todo\": task to do, \"due\": date due (YYYY-MM-DD)}");


func main() {
	flag.Parse();
	parsedItem := ParseInput(todoItem);
	PrettyPrintItem(parsedItem);
}

func PrettyPrintItem (item ParsedTodoItem) (n int, err error) {
	formattedItem, err := json.MarshalIndent(item, "\t", "\t");
	if err != nil {
		return 0, err;
	}
	fmt.Printf("You entered:\n\n\t%s", string(formattedItem));
	return len(formattedItem), nil;
}

func parseDueDate (dueDate string) (parseDueDate time.Time) {
	parsedDueDate, err := time.Parse("2006-01-02", dueDate);

	if err != nil {
		log.Fatal("Invalid due date format. Expected YYYY-MM-DD");
	}
	return parsedDueDate;
}

func ParseInput (input *string) ParsedTodoItem {
	var todoItem TodoItem;
	err := json.Unmarshal([]byte(*input), &todoItem);
	if err != nil {
		log.Fatal("Invalid input format, please check your input and try again.")
	}
	
	parsedDueDate := parseDueDate(todoItem.Due);
	parsedItem := ParsedTodoItem{
		Todo: todoItem.Todo,
		Due: parsedDueDate,
	}
	return parsedItem;
}