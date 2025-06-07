#!/bin/bash

# Функция для запуска теста с выводом разделителя
run_test() {
    echo "Тест: $1"
    echo "Команда: go run . \"$2\" $3"
    echo "$4"
    go run . "$2" $3
}

# Тест 1: Simple word "hello"
run_test "1. Simple word" "hello"      


# Тест 2: Word with CAPS "HELLO"
run_test "2. Word with CAPS" "HELLO"


# Тест 3: Mixed case and space "HeLlo HuMaN"
run_test "3. Mixed case and space" "HeLlo HuMaN"

# Тест 4: Words with numbers "1Hello 2There"
run_test "4. Words with numbers" "1Hello 2There" 

# Тест 5: Line break "Hello\nThere"
run_test "5. Line break" "Hello\nThere"

# Тест 6: Double line break "Hello\n\nThere"
run_test "6. Double line break" "Hello\n\nThere"

# Тест 7: Special characters "{Hello & There #}"
run_test "7. Special characters" "{Hello & There #}"

# Тест 8: String with numbers and spaces 'hello There 1 to 2!'
run_test "8. String with numbers and spaces" "hello There 1 to 2!"

# Тест 9: A mixture of letters, numbers and special characters "MaD3IrA&LiSboN"
run_test "9. A mixture of letters, numbers and special characters" "MaD3IrA&LiSboN"

# Тест 10: A mixture of letters, numbers and special characters "1a\"#FdwHywR&/()="
run_test "10. A mixture of letters, numbers and special characters" "1a\"#FdwHywR&/()="

# Тест 11: Special chars with with curly brackets "{|}~"
run_test "11. Special chars with with curly brackets" "{|}~"

# Тест 12: Special chars with with brackets "[\]^_ 'a"
run_test "12. Special chars with with brackets" "[\]^_ 'a"

# Тест 13: Just RGB "RGB"
run_test "13. Just RGB" "RGB"

# Тест 14: Special simbols ":;<=>?@"
run_test "14. Special simbols" ":;<=>?@"

# Тест 15: More special simbols '\!" #$%&'"'"'()*+,-./'
run_test "15. More special simbols" '\!" #$%&'"'"'()*+,-./'

# Тест 16: Alphabet caps "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
run_test "16. Alphabet caps" "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

# Тест 17: Alphabet "abcdefghijklmnopqrstuvwxyz"
run_test "17. Alphabet caps" "abcdefghijklmnopqrstuvwxyz"

# Тест 18: Four lower case letters and three upper case letters "wantRUN"
run_test "18. Four lower case letters and three upper case letters" "wantRUN"

# Тест 19: Five lower case letters, a space and two numbers "number 95"
run_test "19. Five lower case letters, a space and two numbers" "number 95"

# Тест 20: One upper case letters and 3 special characters "P@$%"
run_test "20. One upper case letters and 3 special characters" "P@$%"

# Тест 21: Two lower case letters, two spaces, one number, two special characters and three upper case letters "no  1 #%CAN"
run_test "21. Two lower case letters, two spaces, one number, two special characters and three upper case letters" "no  1 #%CAN"

run_test "22. Alphabet caps" "ABCDEFGHIJKLMNOPQRSTUVWXYZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZABCDEFGHIJKLMNOPQRSTUVWXYZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZABCDEFGHIJKLMNOPQRSTUVWXYZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZABCDEFGHIJKLMNOPQRSTUVWXYZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZABCDEFGHIJKLMNOPQRSTUVWXYZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ"