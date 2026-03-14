package main

import "fmt"



type Book struct {
	Title       string
	Author      string
	pages       int
	isAvailable bool
}

func newBook(title, author string, pages int) Book {
	return Book{Title: title, Author: author, pages: pages, isAvailable: true}
}

func (b Book) Info() {
	status := "доступна"
	if !b.isAvailable {
		status = "выдана"
	}
	fmt.Printf("Книга: %s, Автор: %s, Страниц: %d, Статус: %s\n",
		b.Title, b.Author, b.pages, status)
}

func (b *Book) Borrow() {
	if b.isAvailable {
		b.isAvailable = false
		fmt.Printf("Книга \"%s\" выдана\n", b.Title)
	} else {
		fmt.Printf("Книга \"%s\" недоступна\n", b.Title)
	}
}

func (b *Book) ReturnBook() {
	b.isAvailable = true
	fmt.Printf("Книга \"%s\" возвращена в библиотеку\n", b.Title)
}

func (b Book) GetPages() int {
	return b.pages
}

func (b *Book) SetPages(p int) {
	if p <= 0 {
		fmt.Println("Ошибка: количество страниц должно быть больше 0")
		return
	}
	b.pages = p
}


type Worker interface {
	Work() string
	GetName() string
}

type Programmer struct {
	Name     string
	Language string
}

type Designer struct {
	Name string
	Tool string
}

func (p Programmer) Work() string {
	return fmt.Sprintf("Программист %s пишет код на %s", p.Name, p.Language)
}

func (p Programmer) GetName() string { return p.Name }

func (d Designer) Work() string {
	return fmt.Sprintf("Дизайнер %s делает макет в %s", d.Name, d.Tool)
}

func (d Designer) GetName() string { return d.Name }

func ShowWork(w Worker) {
	fmt.Printf("Сотрудник: %s\n", w.GetName())
	fmt.Printf("Задача: %s\n\n", w.Work())
}


type Product struct {
	Name     string
	price    float64
	Quantity int
}

func newProduct(name string, price float64, quantity int) Product {
	if price < 0 {
		price = 0
	}
	if quantity < 0 {
		quantity = 0
	}
	return Product{Name: name, price: price, Quantity: quantity}
}

func (p Product) GetPrice() float64 { return p.price }

func (p *Product) SetPrice(newPrice float64) {
	if newPrice < 0 {
		fmt.Println("Ошибка: цена не может быть отрицательной")
		return
	}
	p.price = newPrice
}

func (p *Product) Buy(amount int) {
	if amount <= 0 {
		fmt.Println("Ошибка: количество должно быть больше 0")
		return
	}
	if amount > p.Quantity {
		fmt.Printf("Недостаточно товара \"%s\": в наличии %d\n", p.Name, p.Quantity)
		return
	}
	p.Quantity -= amount
	fmt.Printf("Куплено %d шт. товара \"%s\"\n", amount, p.Name)
}

func (p *Product) Restock(amount int) {
	p.Quantity += amount
	fmt.Printf("Склад пополнен: \"%s\" теперь %d шт.\n", p.Name, p.Quantity)
}

func (p Product) Info() {
	fmt.Printf("Товар: %s | Цена: %.2f | Остаток: %d шт.\n", p.Name, p.price, p.Quantity)
}



func main() {

	fmt.Println("===== Библиотека =====")
	book := newBook("Мастер и Маргарита", "Булгаков", 480)
	book.Info()
	book.Borrow()
	book.Borrow()
	book.ReturnBook()
	book.SetPages(-5)
	book.SetPages(500)
	book.Info()


	fmt.Println("\n===== Сотрудники =====")
	workers := []Worker{
		Programmer{Name: "Али", Language: "Go"},
		Programmer{Name: "Максим", Language: "Python"},
		Designer{Name: "Алина", Tool: "Figma"},
		Designer{Name: "Дана", Tool: "Photoshop"},
	}
	for _, w := range workers {
		ShowWork(w)
	}


	fmt.Println("===== Магазин =====")
	product := newProduct("Ноутбук", 1200.00, 10)
	product.Info()
	product.Buy(3)
	product.Buy(20)
	product.SetPrice(-100)
	product.SetPrice(1100.00)
	product.Restock(5)
	product.Info()
}