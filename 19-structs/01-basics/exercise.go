package basics

import (
    "errors"
    "fmt"
)

// DO NOT REMOVE THIS COMMENT
//go:generate go run ../../exercises-cli.go -student-id=$STUDENT_ID generate

// item represents a store item.
type item struct {
    id    int
    name  string
    price int
}

// game represents a game in the store.
type game struct {
    item
    genre string
}

// newGame returns a new game struct.
func newGame(id int, name string, price int, genre string) game {
    return game{
        item: item{
            id:    id,
            name:  name,
            price: price,
        },
        genre: genre,
    }
}

// String stringifies an item.
func (i item) String() string {
    return fmt.Sprintf("%d: %s costs %d", i.id, i.name, i.price)
}

// String stringifies a game.
func (g game) String() string {
    return fmt.Sprintf(
        "Game %d: %s costs %d of genre %s",
        g.id, g.name, g.price, g.genre,
    )
}

// newGameList creates a game store.
func newGameList() []game {
    return []game{
        newGame(2, "x-com 2", 30, "strategy"),
        newGame(3, "minecraft", 20, "sandbox"),
        newGame(4, "warcraft", 40, "strategy"),
    }
}

// queryById returns the game in the specified store with the given id
// or returns a "no such game" error.
func queryById(games []game, id int) (game, error) {
    for _, g := range games {
        if g.id == id {
            return g, nil
        }
    }

    return game{}, errors.New("no such game")
}

// listNameByPrice returns the names of games priced at or below the given price.
func listNameByPrice(games []game, price int) []string {
    var names []string

    for _, g := range games {
        if g.price <= price {
            names = append(names, g.name)
        }
    }

    return names
}
