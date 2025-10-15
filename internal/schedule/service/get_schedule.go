package service

import (
	"context"
	"fmt"
	"github.com/ffokildam/ictis-schedule/internal/data"
	"github.com/ffokildam/ictis-schedule/internal/infrastructure/log"
	"github.com/ffokildam/ictis-schedule/internal/models"
	"time"
)

func (s *ScheduleService) GetSchedule(ctx context.Context, week int, groupName string) (models.Schedule, error) {
	l := log.FromContext(ctx)

	var ScheduleRes models.Schedule

	start := data.Weeks[week]["start"]
	end := data.Weeks[week]["end"]
	groupUID := data.GroupsMap[groupName]
	if groupUID == "" {
		l.Errorf("Group %s not found", groupName)
		return models.Schedule{}, fmt.Errorf("group UID not found for group %s", groupName)
	}

	//trying to get from redis
	err := s.cache.GetWeeklyGroup(ctx, week, groupUID, &ScheduleRes)
	if err == nil {
		return ScheduleRes, nil
	}

	//falling back to api if not found
	resSched, err := s.api.GetSchedule(ctx, start, end, groupUID)
	if err != nil {
		l.Errorf("api GetSchedule error: %s", err)
		return models.Schedule{}, fmt.Errorf("api GetSchedule error: %s", err)
	}

	var schedule models.Schedule

	loc, _ := time.LoadLocation("Europe/Moscow")
	schedule.UpdateTime = time.Now().In(loc).Format("2006-01-02 15:04:05")

	for _, e := range resSched.Embedded.Events {
		lesson := models.Lesson{
			Topic: e.Name,
			Start: e.Start.Format(time.RFC3339),
			End:   e.End.Format(time.RFC3339),
			Type:  e.TypeID,
		}

		for _, cu := range resSched.Embedded.CourseUnitRealizations {
			if cu.Links.Self.Href == e.Links.CourseUnitRealization.Href {
				lesson.Name = cu.Name
				break
			}
		}

		for _, er := range resSched.Embedded.EventRooms {
			if er.Links.Event.Href == e.Links.Self.Href {
				roomHref := er.Links.Room.Href
				for _, r := range resSched.Embedded.Rooms {
					if r.Links.Self.Href == roomHref {
						lesson.RoomID = r.Name
						break
					}
				}
			}
		}

		for _, ea := range resSched.Embedded.EventAttendees {
			if ea.Links.Event.Href == e.Links.Self.Href {
				personHref := ea.Links.Person.Href
				for _, p := range resSched.Embedded.Persons {
					if p.Links.Self.Href == personHref {
						lesson.Teacher = p.FullName
						break
					}
				}
			}
		}

		switch e.Start.Weekday() {
		case time.Monday:
			schedule.Monday = append(schedule.Monday, lesson)
		case time.Tuesday:
			schedule.Tuesday = append(schedule.Tuesday, lesson)
		case time.Wednesday:
			schedule.Wednesday = append(schedule.Wednesday, lesson)
		case time.Thursday:
			schedule.Thursday = append(schedule.Thursday, lesson)
		case time.Friday:
			schedule.Friday = append(schedule.Friday, lesson)
		case time.Saturday:
			schedule.Saturday = append(schedule.Saturday, lesson)
		}
	}

	s.cache.InsertWeeklyGroup(ctx, week, groupUID, schedule, 1*time.Hour)

	return schedule, nil
}
