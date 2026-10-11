package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type Todo struct {
	text string
	done bool
}

func main() {
	a := app.NewWithID("com.rusich.todo-fyne")

	w := a.NewWindow("Todo")
	w.Resize(fyne.NewSize(500, 500))

	todos := []Todo{}

	input := widget.NewEntry()
	input.SetPlaceHolder("Введите задачу...")

	var list *widget.List

	list = widget.NewList(
		func() int {
			return len(todos)
		},
		func() fyne.CanvasObject {
			check := widget.NewCheck("", nil)
			label := widget.NewLabel("")
			deleteButton := widget.NewButton("Удалить", nil)

			return container.NewHBox(
				check,
				label,
				deleteButton,
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			row := obj.(*fyne.Container)

			check := row.Objects[0].(*widget.Check)
			label := row.Objects[1].(*widget.Label)
			deleteButton := row.Objects[2].(*widget.Button)

			check.SetChecked(todos[id].done)
			label.SetText(todos[id].text)

			check.OnChanged = func(checked bool) {
				todos[id].done = checked
			}

			deleteButton.OnTapped = func() {
				todos = append(todos[:id], todos[id+1:]...)
				list.Refresh()
			}
		},
	)

	addButton := widget.NewButton("Добавить", func() {
		if input.Text == "" {
			return
		}

		todos = append(todos, Todo{
			text: input.Text,
		})

		input.SetText("")
		list.Refresh()
	})

	input.OnSubmitted = func(text string) {
		addButton.OnTapped()
	}

	top := container.NewBorder(
		nil,
		nil,
		nil,
		addButton,
		input,
	)

	w.SetContent(
		container.NewBorder(
			top,
			nil,
			nil,
			nil,
			list,
		),
	)

	w.ShowAndRun()
}
