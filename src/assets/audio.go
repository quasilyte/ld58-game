package assets

import (
	resource "github.com/quasilyte/ebitengine-resource"

	_ "image/png"
)

const (
	AudioNone resource.AudioID = iota

	AudioCash
	AudioCash2
	AudioCash3

	AudioSwordAttack
	AudioSwordAttack2

	AudioDaggerAttack

	AudioBowAttack
	AudioBowAttack2
	AudioBowAttack3

	AudioBluntAttack
	AudioBluntAttack2

	AudioMagicAttack
	AudioMagicAttack2
	AudioMagicAttack3

	AudioFootstep
	AudioFootstep2
	AudioFootstep3

	AudioAckNormal
	AudioAckNormal2
	AudioAckNormal3
	AudioAckNormal4

	AudioAckEvil
	AudioAckEvil2
	AudioAckEvil3
	AudioAckEvil4

	AudioAckSpirit
	AudioAckSpirit2
	AudioAckSpirit3
	AudioAckSpirit4

	AudioDieAwawa
	AudioDieGaah
	AudioDieNormal
	AudioDieMonster
)

func registerAudioResources(loader *resource.Loader) {
	audioResources := map[resource.AudioID]resource.AudioInfo{
		AudioCash:  {Path: "audio/sfx/cash.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioCash2: {Path: "audio/sfx/cash2.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioCash3: {Path: "audio/sfx/cash3.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioSwordAttack:  {Path: "audio/sfx/sword_attack.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioSwordAttack2: {Path: "audio/sfx/sword_attack2.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioDaggerAttack: {Path: "audio/sfx/dagger_attack.wav", Volume: -0.6, Group: SoundGroupEffect},

		AudioBowAttack:  {Path: "audio/sfx/bow_shot.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioBowAttack2: {Path: "audio/sfx/bow_shot2.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioBowAttack3: {Path: "audio/sfx/bow_shot3.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioMagicAttack:  {Path: "audio/sfx/magic_shot.wav", Volume: -0.9, Group: SoundGroupEffect},
		AudioMagicAttack2: {Path: "audio/sfx/magic_shot2.wav", Volume: -0.9, Group: SoundGroupEffect},
		AudioMagicAttack3: {Path: "audio/sfx/magic_shot3.wav", Volume: -0.9, Group: SoundGroupEffect},

		AudioBluntAttack:  {Path: "audio/sfx/blunt_attack.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioBluntAttack2: {Path: "audio/sfx/blunt_attack2.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioFootstep:  {Path: "audio/sfx/footstep.wav", Volume: +1.0, Group: SoundGroupEffect},
		AudioFootstep2: {Path: "audio/sfx/footstep2.wav", Volume: +1.0, Group: SoundGroupEffect},
		AudioFootstep3: {Path: "audio/sfx/footstep3.wav", Volume: +1.0, Group: SoundGroupEffect},

		AudioAckNormal:  {Path: "audio/sfx/ack_normal.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckNormal2: {Path: "audio/sfx/ack_normal2.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckNormal3: {Path: "audio/sfx/ack_normal3.wav", Volume: +0.3, Group: SoundGroupEffect},
		AudioAckNormal4: {Path: "audio/sfx/ack_normal4.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioAckEvil:  {Path: "audio/sfx/ack_evil.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckEvil2: {Path: "audio/sfx/ack_evil2.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckEvil3: {Path: "audio/sfx/ack_evil3.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckEvil4: {Path: "audio/sfx/ack_evil4.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioAckSpirit:  {Path: "audio/sfx/ack_spirit.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckSpirit2: {Path: "audio/sfx/ack_spirit2.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckSpirit3: {Path: "audio/sfx/ack_spirit3.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioAckSpirit4: {Path: "audio/sfx/ack_spirit4.wav", Volume: -0.1, Group: SoundGroupEffect},

		AudioDieAwawa:   {Path: "audio/sfx/die_awawa.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioDieGaah:    {Path: "audio/sfx/die_gaah.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioDieNormal:  {Path: "audio/sfx/die_human.wav", Volume: -0.1, Group: SoundGroupEffect},
		AudioDieMonster: {Path: "audio/sfx/die_monster.wav", Volume: -0.1, Group: SoundGroupEffect},
	}

	for id, res := range audioResources {
		loader.AudioRegistry.Set(id, res)
		loader.LoadAudio(id)
	}
}

func NumSamples(a resource.AudioID) int {
	switch a {
	case AudioCash:
		return 3
	case AudioFootstep:
		return 3
	case AudioSwordAttack:
		return 3
	case AudioBowAttack:
		return 3
	case AudioMagicAttack:
		return 3
	case AudioBluntAttack:
		return 2
	case AudioDaggerAttack:
		return 1
	case AudioAckEvil, AudioAckNormal, AudioAckSpirit:
		return 4
	default:
		return 1
	}
}
