package main

import "fmt"

func handlerFollow(s *state, cmd command) error {
	return nil
}

func handlerListFeedFollows(s *state, cmd command) error {
	return nil
}

func printFeedFollow(username, feedname string) {
	fmt.Printf("* User:          %s\n", username)
	fmt.Printf("* Feed:          %s\n", feedname)
}
