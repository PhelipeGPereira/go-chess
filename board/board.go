package board

var Board = [8][8]string{
    {"r", "n", "b", "q", "k", "b", "n", "r"}, // linha 0 - peças pretas
    {"p", "p", "p", "p", "p", "p", "p", "p"}, // linha 1 - peões pretos
    {".", ".", ".", ".", ".", ".", ".", "."},    // linha 2 - vazio
    {".", ".", ".", ".", ".", ".", ".", "."},    // linha 3 - vazio
    {".", ".", ".", ".", ".", ".", ".", "."},    // linha 4 - vazio
    {".", ".", ".", ".", ".", ".", ".", "."},    // linha 5 - vazio
    {"P", "P", "P", "P", "P", "P", "P", "P"}, // linha 6 - peões brancos
    {"R", "N", "B", "Q", "K", "B", "N", "R"}, // linha 7 - peças brancas
}