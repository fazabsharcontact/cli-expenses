package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type Expense struct {
	Item string `json:"item"`
	Amount int `json:"amount"`
}

const dataFile = "expenses.json"

func loadExpenses() ([]Expense, error) {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Expense{}, nil
		}

		return nil, err
	}
	var list []Expense
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}

	return list, nil
}

func saveExpenses(list []Expense) error {
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(dataFile, data, 0644)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Penggunaan:")
		fmt.Println("  go run . add <nama_item> <nominal>")
		fmt.Println("  go run . list")
		return
	}

	expenses, err := loadExpenses()
	if err != nil {
		fmt.Println("Gagal memuat data:", err)
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 4 {
			fmt.Println("Contoh: go run . add kopi 18000")
			return
		}
		amount, err := strconv.Atoi(os.Args[3])
		if err != nil {
			fmt.Println("Nominal harus berupa angka")
			return
		}
		expenses = append(expenses, Expense{Item: os.Args[2], Amount: amount})
		if err := saveExpenses(expenses); err != nil {
			fmt.Println("Gagal menyimpan data:", err)
			return
		}
		fmt.Printf("Tersimpan: %s (Rp%d)\n", os.Args[2], amount)

	case "list":
		if len(expenses) == 0 {
			fmt.Println("Belum ada pengeluaran.")
			return
		}
		total := 0
		for i, e := range expenses {
			fmt.Printf("%d. %s - Rp%d\n", i+1, e.Item, e.Amount)
			total += e.Amount
		}
		fmt.Printf("Total: Rp%d\n", total)

	default:
		fmt.Println("Perintah tidak dikenal:", os.Args[1])
	}
}