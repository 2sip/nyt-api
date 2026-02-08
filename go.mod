module nyt_api

go 1.25.7

require nyt_api/client v0.0.0-00010101000000-000000000000

require golang.org/x/time v0.14.0 // indirect

replace nyt_api/client => ./client
