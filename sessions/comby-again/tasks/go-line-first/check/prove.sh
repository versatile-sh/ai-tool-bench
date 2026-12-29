prove "builds" go vet -assign=false -unreachable=false . ./ast ./parse ./pm
prove "own tests" twice go test . ./ast ./parse ./pm
