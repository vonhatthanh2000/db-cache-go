## Analytic

Simultaneously 1000 request
100 users

=> max 100 request into the database

## The flow

Call to server
if exist in cache -> return
if not -> read from database -> warm up the data
Remember to do it concurrent

## what to show to employee

Dont make it complicated
Just make up the db with 100 data
Employee just need to run the script to get the result

We need to show exactly how many time it reach to the db

## Complicated Solution

Setup Postgres db and Redis
