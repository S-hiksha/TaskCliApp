package task

import (
"time"
"fmt"
)

type Status string

const(
	StatusPending Status="pending"
	StatusDone Status="done"
)

type Task struct{
	ID int `json:"id"`
	Title string `json:"title"`
	Status Status `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}


func NewTask(id int, title string) (*Task,error){
	if title == ""{
		return nil, fmt.Errorf("failed to create task: title is required")
	}
return &Task{
	ID: id,
Title: title,
Status: StatusPending,
CreatedAt: time.Now(),
},nil
}

func (t *Task) MarkDone(){
	t.Status = StatusDone
}
