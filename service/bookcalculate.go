package service

import "errors"

func calculateAvailableCount(oldTotal, oldAvailable, newTotal int) (int, error) {

	if oldTotal < 0 || oldAvailable < 0 || oldTotal < oldAvailable {
		return -1, errors.New("Numbers Wrong!")
	}

	if oldTotal < 1 {
		return -1, errors.New("The book have 0 rested")
	}
	if newTotal < 1 {
		return 0, errors.New("The book have 0 rested")
	}

	borrowed := oldTotal - oldAvailable
	if borrowed > newTotal {
		return -1, errors.New("Wrong newTotal!")
	}

	newAvailable := newTotal - borrowed

	return newAvailable, nil

}
