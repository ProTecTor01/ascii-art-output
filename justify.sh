#!/usr/bin/env bash
run_test() {
    echo "Тест: $1"
    echo "Команда: go run . \"$2\" $3"
    echo "$4"
    go run . --align=center "$2" $3
}

run_test --align right something standard
run_test --align=right left standard
run_test --align=left right standard
run_test --align=center hello shadow
run_test --align=justify "1 Two 4" shadow

cd "$INITIALD"