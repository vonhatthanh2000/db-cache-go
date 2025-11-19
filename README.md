## DB cache problem

The solution point out the flow of trying to hit the cache first before diving deep into DB

## Guide

run
`go test`

`dbhit` variable represent the number of time it point to the db to get db

This solution mimic 1000 request, but only 100 time it reach db

`go func` to represent the concurrent
waitGroup to make sure all goroutines are finish
