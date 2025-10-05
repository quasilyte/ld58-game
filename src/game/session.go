package game

import "github.com/quasilyte/ld58-game/src/dat"

type Session struct {
	Campaign *dat.Campaign
}

func (s *Session) Mission() *dat.Mission {
	return dat.MissionList[s.Campaign.Mission]
}
