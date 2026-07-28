package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Expense struct {
	ID          int       `json:"ID"`
	Date        time.Time `json:"Date"`
	Description string    `json:"Description"`
	Amount      int       `json:"Amount"`
}

type Data struct {
	Expenses []Expense `json:"Expenses"`
	Budget   int       `json:"Budget"`
	Date     time.Time `json:"Date"`
}

func LoadData() (Data, error) {
	list, err := os.ReadFile("list.json")
	if os.IsNotExist(err) {
		return Data{}, nil
	} else if err != nil {
		return Data{}, err
	}

	var data Data
	if err = json.Unmarshal(list, &data); err != nil {
		return Data{}, err
	}
	if data.Date.Month() != time.Now().Month() {
		BudgetSet(&data, 0)
	}
	return data, err
}

func SaveData(data Data) error {
	databyte, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile("list.json", databyte, 0644)
}

func AddExpense(expenseList *[]Expense, d string, amount int) error {
	id := 1
	if len(*expenseList) > 0 {
		id = (*expenseList)[len(*expenseList)-1].ID + 1
	}
	if d[0] == '"' && d[len(d)-1] == '"' {
		d = d[1 : len(d)-1]
	}

	newExpense := Expense{
		ID:          id,
		Date:        time.Now(),
		Description: d,
		Amount:      amount,
	}
	*expenseList = append(*expenseList, newExpense)
	fmt.Println("Expense added successfully (ID:" + strconv.Itoa(id) + ")")
	return nil
}

func WriteExpenseList(expensList []Expense) {
	fmt.Println("ID " + "DATE " + "DESCRIPTION " + "AMOUNT")
	for _, expense := range expensList {
		fmt.Println(strconv.Itoa(expense.ID) + " " + expense.Date.Format("02.01.2006") + " " + expense.Description + " " + strconv.Itoa(expense.Amount) + "$")
	}
}

func DeleteExpense(expenseList *[]Expense, i int) {
	for num, expense := range *expenseList {
		if expense.ID == i {
			*expenseList = append((*expenseList)[:num], (*expenseList)[num+1:]...)
			return
		}
	}
	fmt.Println("Нет такого ID")
}

func Sum(expenseList []Expense) int {
	sum := 0
	for _, expense := range expenseList {
		sum += expense.Amount
	}
	return sum
}

func SumMonth(expenseList []Expense, m int) int {
	sum := 0
	for _, expense := range expenseList {
		if int(expense.Date.Month()) == m {
			sum += expense.Amount
		}
	}
	return sum
}

func BudgetSet(data *Data, s int) {
	data.Budget = s
	data.Date = time.Now()
}

func main() {
	data, err := LoadData()
	if err != nil {
		fmt.Println(err)
	}

loop:
	for {
		scanner := bufio.NewScanner(os.Stdin)
		if ok := scanner.Scan(); !ok {
			fmt.Print("Ошибка ввода")
		}
		text := scanner.Text()
		fields := strings.Fields(text)

		switch fields[0] {
		case "add":
			if len(fields) == 5 && fields[1] == "--description" && fields[3] == "--amount" {
				price, err := strconv.Atoi(fields[4])
				if err != nil {
					fmt.Println("Неверные параметры")
					break
				}
				if data.Budget == 0 {
					AddExpense(&(data.Expenses), fields[2], price)
				} else if (Sum(data.Expenses) + price) > data.Budget {
					fmt.Println("Бюджет не позволяет!")
				} else {
					AddExpense(&(data.Expenses), fields[2], price)
				}
			} else {
				fmt.Println("Неверные параметры")
			}
		case "list":
			WriteExpenseList(data.Expenses)
		case "delete":
			if len(fields) == 3 && fields[1] == "--id" {
				deleteid, err := strconv.Atoi(fields[2])
				if err != nil {
					fmt.Println(err)
					break
				}
				DeleteExpense(&data.Expenses, deleteid)
			} else {
				fmt.Println("Неправильные параметры")
			}
		case "summary":
			if len(fields) == 1 {
				fmt.Println(Sum(data.Expenses))
			} else if len(fields) == 3 && fields[1] == "--month" {
				month, err := strconv.Atoi(fields[2])
				if err != nil {
					fmt.Println("Неправильные параметры")
					break
				}

				sum := SumMonth(data.Expenses, month)
				if sum == 0 {
					fmt.Println("Не было трат за месяц")
				} else {
					fmt.Println(sum)
				}
			} else {
				fmt.Println("Неправильные параметры")
			}
		case "end":
			break loop
		case "budget":
			if len(fields) == 3 && fields[1] == "--money" {
				money, err := strconv.Atoi(fields[2])
				if err != nil {
					fmt.Println("Неправильные параметры")
				}
				BudgetSet(&data, money)
			} else if len(fields) == 1 {
				fmt.Print(Sum(data.Expenses))
				fmt.Print("/")
				fmt.Println(data.Budget)
			} else {
				fmt.Println("Неправильные параметры")
			}
		case "help":
			fmt.Println("Команды:\nhelp - список команд\nadd --description <text> --amount <price> - добавить трату\nlist - список трат\nsummary - сумма трат\nsummary --month <number> - сумма за месяц\ndelete --id <id> - удалить трату\nend - закончить программу\nbudget --money <budget> - установить бюджет на месяц\nbudget - посмотреть доступный бюджет")
		default:
			fmt.Println("Команда не распознана")
		}
	}

	if err = SaveData(data); err != nil {
		fmt.Println(err)
	}

}
