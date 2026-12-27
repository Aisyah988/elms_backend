// Command hashpw mencetak hash argon2id dari password, untuk membuat akun awal secara manual.
//
// Pemakaian: go run ./tools/hashpw "PasswordAisyah12345"
package main

import (
	"fmt"
	"os"

	"github.com/Aisyah988/elms_backend/utils"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, `pemakaian: go run ./tools/hashpw "<password>"`)
		os.Exit(2)
	}
	hash, err := utils.NewArgon2idHasher().Hash(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(hash)
}
