package main

import(
	"bufio"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
)

type ToDoList struct{
	ToDoCount int
	ToDos []string
}

func errorCheck(err error){
	if err != nil {
		log.Fatal(err)
	}
}

func wrirte(writer http.ResponseWriter, msg string){
	_, err := writer.Write([]byte(msg))
	errorCheck(err)
}

func getStrings(fileName string) []string{
	file, err := os.Open(fileName)
	if os.IsNotExist(err){
		return nil
	}
	errorCheck(err)
	defer file.Close()
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan(){
		lines = append(lines, scanner.Text())
	}
	err = scanner.Err()
	errorCheck(err)
	return lines
}

func englishHandler(writer http.ResponseWriter, r *http.Request){
	wrirte(writer, "Hello, Internet!")
}

func spanishHandler(writer http.ResponseWriter, r *http.Request){
	wrirte(writer, "Hola, Mundo!")
}

func interactHandler(writer http.ResponseWriter, r *http.Request){
	todoVals := getStrings("todods.txt")
	fmt.Printf("%#v\n", todoVals)
	tmpl, err := template.ParseFiles("view.html")
	errorCheck(err)
	todos := ToDoList{
		ToDoCount: len(todoVals),
		ToDos: todoVals,
	}
	err = tmpl.Execute(writer, todos)
	errorCheck(err)
}

func newHandler(writer http.ResponseWriter, r *http.Request){
	todoVals := getStrings("todods.txt")
	fmt.Printf("%#v\n", todoVals)
	tmpl, err := template.ParseFiles("new.html")
	errorCheck(err)
	err = tmpl.Execute(writer, nil)
	errorCheck(err)
}

func createHandler(writer http.ResponseWriter, r *http.Request){
	todo := r.FormValue("todo")
	options := os.O_WRONLY |os.O_APPEND | os.O_CREATE
	file, err := os.OpenFile("todods.txt", options, os.FileMode(0600))
	errorCheck(err)
	_, err = fmt.Fprintln(file, todo)
	errorCheck(err)
	err = file.Close()
	errorCheck(err)
	http.Redirect(writer, r, "/interact", http.StatusTemporaryRedirect)
}

func rootHandler(writer http.ResponseWriter, r *http.Request){
	http.Redirect(writer, r, "/interact", http.StatusTemporaryRedirect)
}

func main(){
	http.HandleFunc("/", rootHandler)
	http.HandleFunc("/english", englishHandler)
	http.HandleFunc("/spanish", spanishHandler)
	http.HandleFunc("/interact", interactHandler)
	http.HandleFunc("/new", newHandler)
	http.HandleFunc("/create", createHandler)
	http.ListenAndServe(":8080", nil)
}