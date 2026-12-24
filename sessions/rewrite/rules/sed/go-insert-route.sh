sed -i -E 's/InsertRoute\(([^,]+), ([^,]+), /InsertRoute(\2, \1, /' *.go
