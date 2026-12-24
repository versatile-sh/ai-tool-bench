set -e
trap 'rm -f places_check_test.go' EXIT
cp checks/places.txt places_check_test.go
go test -count=1 -run "^TestCheck/$1\$" . 
