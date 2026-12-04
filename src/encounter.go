package main

import (
	"math"
	"math/rand"
	"time"
)

var petConversations = [][2]string{
	{"생일 축하해! 🎉", "고마워! 케이크 같이 먹자!"},
	{"오늘 뭐 하고 놀까?", "같이 산책하자!"},
	{"모자가 잘 어울려!", "너도 멋진데?"},
}

type petEncounter struct {
	first, second *pet
	tug           bool
	answered      bool
	started       time.Time
	reply         string
}

func (p *pet) placeNear(near *pet) {
	for _, offset := range []float64{0.9, -0.9, 1.8, -1.8} {
		x := near.x + offset*float64(p.sw)
		if p.valid(x, near.y) && spawnSpotFree(x, near.y, p) {
			p.x, p.y = x, near.y
			return
		}
	}
}

func spawnSpotFree(x, y float64, p *pet) bool {
	for _, other := range pets {
		if math.Abs(other.x-x) < float64(p.sw)*0.7 && math.Abs(other.y-y) < float64(p.sh)*0.5 {
			return false
		}
	}
	return true
}

func (p *pet) updateWithEncounters() {
	now := time.Now()
	if meeting := p.encounter; meeting != nil {
		p.tick++
		if meeting.first == p {
			meeting.update(now)
		}
		return
	}
	p.update()
	if p.canMeet(now) {
		if other := p.nearbyPet(now); other != nil {
			p.startEncounter(other, now)
		}
	}
}

func (p *pet) canMeet(now time.Time) bool {
	return p.encounter == nil && !p.pressing && !now.Before(p.nextMeeting) &&
		(p.state == "idle" || p.state == "walk") && p.grounded()
}

func (p *pet) nearbyPet(now time.Time) *pet {
	var nearest *pet
	maxDistance := float64(p.sw) * 1.25
	for _, other := range pets {
		if other == p || math.Abs(other.y-p.y) > 12*p.dpi {
			continue
		}
		distance := math.Abs(other.x - p.x)
		if distance < maxDistance && other.canMeet(now) &&
			p.valid((p.x+other.x)/2, p.y) {
			maxDistance, nearest = distance, other
		}
	}
	return nearest
}

func (p *pet) startEncounter(other *pet, now time.Time) {
	tug := p.nextTug
	meeting := &petEncounter{first: p, second: other, tug: tug, started: now}
	p.encounter, other.encounter = meeting, meeting
	p.bubble, other.bubble = nil, nil
	p.facing, other.facing = 1, -1
	if p.x > other.x {
		p.facing, other.facing = -1, 1
	}
	if tug {
		p.setState("walk", 0)
		other.setState("walk", 0)
		p.say("이리 와!", 0.7)
		return
	}
	p.setState("idle", 0)
	other.setState("idle", 0)
	lines := petConversations[rand.Intn(len(petConversations))]
	p.say(lines[0], 1.4)
	meeting.reply = lines[1]
}

func (e *petEncounter) update(now time.Time) {
	elapsed := now.Sub(e.started)
	if e.tug {
		e.updateTug(elapsed)
		return
	}
	if elapsed >= 3*time.Second {
		e.first.leaveEncounter()
	} else if elapsed >= 1500*time.Millisecond && !e.answered {
		e.second.say(e.reply, 1.4)
		e.answered = true
	}
}

func (e *petEncounter) updateTug(elapsed time.Duration) {
	puller, pulled := e.first, e.second
	switch {
	case elapsed >= 1500*time.Millisecond:
		e.first.leaveEncounter()
		return
	case elapsed >= 750*time.Millisecond:
		puller, pulled = pulled, puller
		if !e.answered {
			puller.say("이번엔 내 차례!", 0.7)
			e.answered = true
		}
	}
	// 당기는 쪽이 뒤로 물러나고 상대는 같은 방향으로 조금 더 움직인다.
	direction := -float64(puller.facing)
	puller.x, _ = puller.moveX(puller.x, puller.y, direction*puller.dpi)
	pulled.x, _ = pulled.moveX(pulled.x, pulled.y, direction*2*pulled.dpi)
}

func (p *pet) leaveEncounter() {
	meeting := p.encounter
	if meeting == nil {
		return
	}
	next := time.Now().Add(time.Duration(rnd(5, 8)) * time.Second)
	for _, member := range [2]*pet{meeting.first, meeting.second} {
		member.encounter = nil
		member.nextMeeting = next
		member.nextTug = !meeting.tug
		member.bubble = nil
		member.setState("idle", rnd(fps, fps*2))
	}
}
