package main

import (
	"errors"
	"fmt"
	"math"
)

// 2

// func main() {
// 	fmt.Println("Hello, World!")
// }

/// 3

// func hello(name string) string {
// 	return "Привет, " + name + "!"
// }

// func printEven(a, b int64) error {
// 	if a > b {
// 		return errors.New("левая граница больше правой")
// 	}
// 	for i := a; i <= b; i++ {
// 		if i%2 == 0 {
// 			fmt.Println(i)
// 		}
// 	}
// 	return nil
// }

// func main() {
// 	// hello
// 	fmt.Println(hello("Мир"))

// 	// printEven без ошибки
// 	err := printEven(1, 10)
// 	if err != nil {
// 		fmt.Println(err)
// 	}

// 	// printEven с ошибкой
// 	err = printEven(10, 1)
// 	if err != nil {
// 		fmt.Println(err)
// 	}
// }

//// 4

// func formatIP(addr [4]byte) string {
// 	return fmt.Sprintf("%d.%d.%d.%d", addr[0], addr[1], addr[2], addr[3])
// }

// func listEven(a, b int64) ([]int64, error) {
// 	if a > b {
// 		return nil, errors.New("левая граница больше правой")
// 	}
// 	var r []int64
// 	for i := a; i <= b; i++ {
// 		if i%2 == 0 {
// 			r = append(r, i)
// 		}
// 	}
// 	return r, nil
// }

// func main() {
// 	fmt.Println(formatIP([4]byte{127, 0, 0, 1}))

// 	r, err := listEven(1, 10)
// 	fmt.Println(r, err)

// 	r, err = listEven(10, 1)
// 	fmt.Println(r, err)
// }

///// 5

// func charCount(s string) map[rune]int {
// 	m := make(map[rune]int)
// 	for _, c := range s {
// 		m[c]++
// 	}
// 	return m
// }

// func main() {
// 	fmt.Println(charCount("hello"))
// 	fmt.Println(charCount("привет"))
// 	fmt.Println(charCount(""))
// }

////// 6

// // Точка
// type Point struct {
// 	X, Y float64
// }

// // Отрезок
// type Segment struct {
// 	Start, End Point
// }

// func (s Segment) Length() float64 {
// 	dx := s.End.X - s.Start.X
// 	dy := s.End.Y - s.Start.Y
// 	return math.Sqrt(dx*dx + dy*dy)
// }

// // Треугольник
// type Triangle struct {
// 	A, B, C Point
// }

// func (t Triangle) Area() float64 {
// 	// Длины сторон
// 	a := Segment{t.B, t.C}.Length()
// 	b := Segment{t.A, t.C}.Length()
// 	c := Segment{t.A, t.B}.Length()
// 	// Полупериметр
// 	p := (a + b + c) / 2
// 	// Формула Герона
// 	return math.Sqrt(p * (p - a) * (p - b) * (p - c))
// }

// // Круг
// type Circle struct {
// 	Center Point
// 	Radius float64
// }

// func (c Circle) Area() float64 {
// 	return math.Pi * c.Radius * c.Radius
// }

// // Интерфейс
// type Shape interface {
// 	Area() float64
// }

// func printArea(s Shape) {
// 	fmt.Println(s.Area())
// }

// func main() {
// 	// Точки
// 	p1 := Point{0, 0}
// 	p2 := Point{3, 0}
// 	p3 := Point{0, 4}

// 	// Отрезок
// 	s := Segment{p1, p2}
// 	fmt.Println("Длина отрезка:", s.Length())

// 	// Треугольник
// 	t := Triangle{p1, p2, p3}
// 	fmt.Println("Площадь треугольника:", t.Area())

// 	// Круг
// 	c := Circle{p1, 5}
// 	fmt.Println("Площадь круга:", c.Area())

// 	// Интерфейс
// 	fmt.Print("Через интерфейс (треугольник): ")
// 	printArea(t)
// 	fmt.Print("Через интерфейс (круг): ")
// 	printArea(c)
// }

/////// 7

// Задание 3
func hello(name string) string {
	return "Привет, " + name + "!"
}

func printEven(a, b int64) error {
	if a > b {
		return errors.New("левая граница больше правой")
	}
	for i := a; i <= b; i++ {
		if i%2 == 0 {
			fmt.Println(i)
		}
	}
	return nil
}

// Задание 4
func formatIP(addr [4]byte) string {
	return fmt.Sprintf("%d.%d.%d.%d", addr[0], addr[1], addr[2], addr[3])
}

func listEven(a, b int64) ([]int64, error) {
	if a > b {
		return nil, errors.New("левая граница больше правой")
	}
	var r []int64
	for i := a; i <= b; i++ {
		if i%2 == 0 {
			r = append(r, i)
		}
	}
	return r, nil
}

// Задание 5
func charCount(s string) map[rune]int {
	m := make(map[rune]int)
	for _, c := range s {
		m[c]++
	}
	return m
}

// Задание 6
type Point struct{ X, Y float64 }
type Segment struct{ Start, End Point }

func (s Segment) Length() float64 {
	dx := s.End.X - s.Start.X
	dy := s.End.Y - s.Start.Y
	return math.Sqrt(dx*dx + dy*dy)
}

type Triangle struct{ A, B, C Point }

func (t Triangle) Area() float64 {
	a := Segment{t.B, t.C}.Length()
	b := Segment{t.A, t.C}.Length()
	c := Segment{t.A, t.B}.Length()
	p := (a + b + c) / 2
	return math.Sqrt(p * (p - a) * (p - b) * (p - c))
}

type Circle struct {
	Center Point
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Shape interface{ Area() float64 }

func printArea(s Shape) { fmt.Println(s.Area()) }

// Задание 7: main с проверкой всего
func main() {
	// Задание 3
	fmt.Println(" Задание 3 ")
	fmt.Println(hello("Мир"))
	printEven(1, 5)
	err := printEven(5, 1)
	if err != nil {
		fmt.Println("Ошибка:", err)
	}
	fmt.Println()

	// Задание 4
	fmt.Println(" Задание 4 ")
	fmt.Println(formatIP([4]byte{127, 0, 0, 1}))
	r, _ := listEven(1, 5)
	fmt.Println(r)
	_, err = listEven(5, 1)
	fmt.Println("Ошибка:", err)
	fmt.Println()

	// Задание 5
	fmt.Println(" Задание 5 ")
	fmt.Println(charCount("hello"))
	fmt.Println(charCount("привет"))
	fmt.Println()

	// Задание 6
	fmt.Println(" Задание 6 ")
	p1, p2, p3 := Point{0, 0}, Point{3, 0}, Point{0, 4}
	s := Segment{p1, p2}
	fmt.Println("Длина отрезка:", s.Length())
	t := Triangle{p1, p2, p3}
	fmt.Println("Площадь треугольника:", t.Area())
	c := Circle{p1, 5}
	fmt.Println("Площадь круга:", c.Area())
	printArea(t)
	printArea(c)
}
