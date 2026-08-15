import { Transform, Type } from 'class-transformer'
import { Card } from '../card'
import { enumKeyMapToClassValue } from './enum-map-utils'
import { IsEnum, IsOptional } from 'class-validator'
import { PlayerId } from '../player-id'
import 'reflect-metadata'

export class Trick {
	@Type(() => Map<PlayerId, Card>)
	@Transform(enumKeyMapToClassValue(Card))
	playedCards: Map<PlayerId, Card>

	@IsEnum(PlayerId)
	startingPlayer: PlayerId

	@IsEnum(PlayerId)
	@IsOptional()
	winner?: PlayerId

	constructor(
		playedCards: Map<PlayerId, Card>,
		startingPlayer: PlayerId,
		winner?: PlayerId
	) {
		this.playedCards = playedCards
		this.startingPlayer = startingPlayer
		this.winner = winner
	}
}
