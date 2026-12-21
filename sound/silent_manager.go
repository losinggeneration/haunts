// Stubbed version of the sound manager - lets us test things without having
// to link in fmod.

//go:build nosound
// +build nosound

package sound

import (
	"github.com/MobRulesGames/haunts/base"
	"github.com/MobRulesGames/haunts/sprite"
)

func Init()                                 {}
func MapSounds(m map[string]string)         {}
func trigger(s *sprite.Sprite, name string) {}
func PlaySound(p base.Path)                 {}
func SetBackgroundMusic(file string)        {}
