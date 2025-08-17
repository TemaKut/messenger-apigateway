package sessionstorage

import (
	"slices"
)

type userSessionBucket struct {
	userSessions map[string][]string
}

func newUserSessionBucket() *userSessionBucket {
	return &userSessionBucket{
		userSessions: make(map[string][]string),
	}
}

func (us *userSessionBucket) userSessionAdd(userId string, sessionId string) {
	_, ok := us.userSessions[userId]
	if !ok {
		us.userSessions[userId] = []string{sessionId}

		return
	}

	us.userSessions[userId] = uniqueSlice(append(us.userSessions[userId], sessionId))
}

func (us *userSessionBucket) userSessionRemove(userId string, sessionId string) {
	sessions, ok := us.userSessions[userId]
	if !ok {
		return
	}

	us.userSessions[userId] = slices.DeleteFunc(sessions, func(id string) bool {
		return id == sessionId
	})
}

func (us *userSessionBucket) getUserSessions(userId string) []string {
	sessions, ok := us.userSessions[userId]
	if !ok {
		return []string{}
	}

	return sessions
}
