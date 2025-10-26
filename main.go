package main

import (
    "fmt"
    "time"
)

// 1. Базовая структура с полями разных типов
type Person struct {
    ID        int
    FirstName string
    LastName  string
    Age       int
    IsActive  bool
    CreatedAt time.Time
}

// 2. Структура с вложенными структурами
type Address struct {
    City    string
    Street  string
    ZipCode string
}

type Employee struct {
    Person  // Встроенное поле (embedding)
    Address Address
    Salary  float64
}

// 3. Структура с тегами для сериализации
type User struct {
    UserID    int    `json:"user_id"`
    Username  string `json:"username"`
    Password  string `json:"-"` // Поле игнорируется при сериализации
}

func main() {
    // Создание экземпляра структуры
    p1 := Person{
        ID:        1,
        FirstName: "Ivan",
        LastName:  "Petrov",
        Age:       30,
        IsActive:  true,
        CreatedAt: time.Now(),
    }

    // Доступ к полям
    fmt.Printf("Имя: %s, Фамилия: %s\n", p1.FirstName, p1.LastName)

    // Явное обновление поля
    p1.Age = 31

    // Создание с нулевыми значениями
    var p2 Person
    p2.FirstName = "Anna"

    // Указатели на структуры
    p3 := &Person{
        ID:   2,
        Age:  25,
    }
    (*p3).LastName = "Sidorova" // Явное разыменование
    p3.FirstName = "Olga"       // Неявное разыменование (синтаксический сахар)

    // Вложенные структуры
    emp := Employee{
        Person: Person{
            FirstName: "Sergey",
            LastName:  "Ivanov",
        },
        Address: Address{
            City:    "Moscow",
            Street:  "Lenina",
            ZipCode: "123456",
        },
        Salary: 100000,
    }

    // Доступ к вложенным полям
    fmt.Printf("Город: %s\n", emp.Address.City)
    fmt.Printf("Имя из встроенной структуры: %s\n", emp.FirstName) // Прямой доступ

    // Сравнение структур
    p4 := Person{ID: 1, FirstName: "Ivan"}
    p5 := Person{ID: 1, FirstName: "Ivan"}
    fmt.Println("Структуры равны:", p4 == p5) // true

    // Использование конструктора
    p6 := NewPerson("Pavel", "Volkov")
    fmt.Printf("Создан через конструктор: %+v\n", p6)
}

// Конструктор для структуры
func NewPerson(firstName, lastName string) *Person {
    return &Person{
        FirstName: firstName,
        LastName:  lastName,
        CreatedAt: time.Now(),
        IsActive:  true,
    }
}