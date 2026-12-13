package main

type URLRepository interface {
	Create(url URL) error
}
