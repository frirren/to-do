package scanner

import (
	"fmt"
	"todoapp/todo"
)
func printPromp() {
	fmt.Print("Введите команду: ")
}

func printExit() {
	fmt.Println("Завершение работы... До скорого")
}

func printAdd(title string) {
	fmt.Println("задача '" + title + "'успешно добавлена")
	fmt.Println("")
}
func printTasks(tasks, map[string]todo.Task) {
	pp.Println("Список дел:", tasks)
		fmt.Println("")
}
func printDone(title string) {
	fmt.Println("задача '" + title"'помечена как выполненная")
	fmt.Println("")
}
func printDel(title string) {
	fmt.Println("Задача '" + title + "'успешно удалена")
	fmt.Println("")
}