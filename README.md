# hakjoke
Gets joke from icanhazdadjoke.com, prints it

# Installation

```
go get -u github.com/hakluke/hakjoke
```

# Usage
Run command. Get joke.

```
~$ hakjoke
Why did the melons plan a big wedding? Because they cantaloupe!
~$ hakjoke
A termite walks into a bar and asks “Is the bar tender here?”
~$ hakjoke
How does a dyslexic poet write? Inverse.
~$ hakjoke
Why was ten scared of seven? Because seven ate nine.
```

Search for jokes matching a term with `-search`:

```
~$ hakjoke -search hipster
How did the hipster burn the roof of his mouth? He ate the pizza before it was cool.
How much does a hipster weigh? An instagram.
How many hipsters does it take to change a lightbulb? Oh, it's a really obscure number. You've probably never heard of it.
```

Requests time out after 10 seconds. If the API fails or returns an unusable response, `hakjoke` prints an error to stderr and exits with a non-zero status.
