Gator RSS Feed manager

Tools needed:
go toolchain (minimum version 1.26+)
psqlc
goose

Description:

Gator is a RSS feed aggregator that manages users and feeds with features such as fetching feeds unmarshaling and storing them , creating users following feeds and more.

How To Run:

Firstly, using the go toolchain run `go build` to compile the project
To run any of the commands created you would run `go . COMMAND ARG`
See the commands that are currently registered in main.go

Contributing:

Database updates and queries:
All database related scripts can be found in the sql folder split in two:
schema: this is where the migration scripts reside, if any alterations to tables or new table creations add a new migration file which has to be in sequence
queries: where all the queries exist, its currently structured where each script is named after the table and contains queries related to the table

Adding or Altering commands:
All commands are found in the internal/commands folder and must be registered in main.go to be used by the user
