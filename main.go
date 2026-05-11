package main

import (
    "fmt"
    "github.com/PhelipeGPereira/go-chess.git/board"
		"bufio"
		"os"
		"strings"
)

func main() {
    for i := 0; i < 8; i++ {
        fmt.Print(8-i, " ")
        for j := 0; j < 8; j++ {
            fmt.Print(board.Board[i][j], " ")
        }
        fmt.Println()
    }

    cols := "abcdefgh"
    fmt.Print("  ")
    for j := 0; j < 8; j++ {
        fmt.Print(string(cols[j]), " ")
    }
    fmt.Println()

reader := bufio.NewReader(os.Stdin)
fmt.Print("Sua jogada: ")
input, _ := reader.ReadString('\n')
fmt.Println("Você digitou:", input)

parts := strings.Fields(input)
if len(parts) != 2 {
    fmt.Println("Formato inválido! Use: e2 e4")
    return
}

from := parts[0] // "e2"
to := parts[1]   // "e4"
fmt.Println("De:", from, "Para:", to)
}