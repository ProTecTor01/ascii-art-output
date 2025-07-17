#!/bin/bash

# Функция для запуска теста с выводом разделителя
run_test() {
    local description="$1"
    local input="$2"
    local banner="${3:-standard}"        # Default to 'standard' if not provided
    local align="${4:---align=left}"     # Default alignment is left

    echo "=============================="
    echo "Тест: $description"
    echo "Команда: go run . $align \"$input\" $banner"
    go run . $align "$input" $banner
    echo "=============================="
    echo
}

# Тесты на выравнивание

run_test "1. Align=right" "something" standard --align=right
run_test "2. Align=right" "left" standard --align=right
run_test "3. Align=left" "right" standard --align=left
run_test "4. Align=center" "hello" shadow --align=center
run_test "5. Align=justify" "1 Two 4" shadow --align=justify
run_test "6. Align=right" "23/32" standard --align=right
run_test "7. Align=center" "#$%&\"" thinkertoy --align=center
run_test "8. Align=left" "23Hello World!" standard --align=left
run_test "9. Align=justify" "HOW are YOU?!" thinkertoy --align=justify
run_test "10. Align=right" "r -> B -> g" shadow --align=right
run_test "11. Align=right (small terminal)" "abcd" shadow --align=right
run_test "12. Align=center" "ola" standard --align=center
run_test "13. Align=left" "RANDOM string" standard --align=left
run_test "14. Align=justify" "lc 123 76" standard --align=justify
run_test "15. Align=right" "&*\$!" standard --align=right
run_test "16. Align=center" "kU 123 D20" standard --align=center
