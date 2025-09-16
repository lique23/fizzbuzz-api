# FizzBuzz API

This is a simple Golang FizzBuzz API. It replaces numbers with fizz, buzz or fizzbuzz and keeps stats of requests.

## How to run:

Make sure Go is installed (go version)

Open project folder

Run: go run main.go

## TESTS (in browser):
Quick Browser Test URLs

Standard FizzBuzz – http://localhost:8080/fizzbuzz?int1=3&int2=5&limit=15&str1=fizz&str2=buzz

Swap numbers – http://localhost:8080/fizzbuzz?int1=2&int2=3&limit=6&str1=foo&str2=bar

Limit = 1 – http://localhost:8080/fizzbuzz?int1=2&int2=3&limit=1&str1=foo&str2=bar

int1 and int2 same – http://localhost:8080/fizzbuzz?int1=3&int2=3&limit=5&str1=fizz&str2=buzz

Non-integer value – http://localhost:8080/fizzbuzz?int1=abc&int2=5&limit=15&str1=fizz&str2=buzz

Negative value – http://localhost:8080/fizzbuzz?int1=-3&int2=5&limit=15&str1=fizz&str2=buzz

Stats after requests – http://localhost:8080/stats


### Notes:

GET or POST work

Stats are in memory only, they disapear after restart

Big limits use concurrency for faster results