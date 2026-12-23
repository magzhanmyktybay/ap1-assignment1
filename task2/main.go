package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id, title, author string
	pages             int
}

func (b Book) ID() string    { return b.id }
func (b Book) Title() string { return b.title }
func (b Book) LoanDays() int { return 21 }

func (b Book) String() string {
	return fmt.Sprintf("Book %s %q", b.id, b.title)
}

type Magazine struct {
	id, title string
	issue     int
}

func (m Magazine) ID() string    { return m.id }
func (m Magazine) Title() string { return m.title }
func (m Magazine) LoanDays() int { return 7 }

func (m Magazine) String() string {
	return fmt.Sprintf("Magazine %s %q", m.id, m.title)
}

type DVD struct {
	id, title string
	minutes   int
}

func (d DVD) ID() string    { return d.id }
func (d DVD) Title() string { return d.title }
func (d DVD) LoanDays() int { return 3 }

func (d DVD) String() string {
	return fmt.Sprintf("DVD %s %q", d.id, d.title)
}

type ByTitle []Item

func (items ByTitle) Len() int { return len(items) }

func (items ByTitle) Less(i, j int) bool {
	return strings.ToLower(items[i].Title()) < strings.ToLower(items[j].Title())
}

func (items ByTitle) Swap(i, j int) {
	items[i], items[j] = items[j], items[i]
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("by %s, %d pages", v.author, v.pages)
	case Magazine:
		return fmt.Sprintf("issue %d", v.issue)
	case DVD:
		return fmt.Sprintf("%d min", v.minutes)
	default:
		return it.Title()
	}
}

func main() {
	items := []Item{
		Book{"B-1", "The Gopher's Handbook", "A. Gopher", 352},
		Book{"B-2", "web Apps with Gin", "D. Coder", 280},
		Magazine{"M-7", "Go Monthly", 42},
		Magazine{"M-3", "Algorithms Today", 7},
		DVD{"D-1", "Gophers in Space", 95},
	}

	sort.Sort(ByTitle(items))
	borrowed := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	for _, it := range items {
		due := DueDate(it, borrowed)
		fmt.Printf("%-5s%-23s%-25sdue %s\n", it.ID(), it.Title(), Describe(it), due.Format("02 Jan 2006"))
	}

	fmt.Println(items[0].(fmt.Stringer))
	fmt.Println(items[2].(fmt.Stringer))
}
