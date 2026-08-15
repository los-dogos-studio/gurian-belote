import {
	IsEnum,
	IsInt,
	IsOptional,
	IsString,
	ValidateNested,
} from 'class-validator'
import type { PlayerId } from '../player-id'
import type { TeamId } from '../team-id'
import { Transform, Type } from 'class-transformer'
import 'reflect-metadata'
import { enumKeyMap } from './enum-map-utils'
import {
	FreeTrumpSelectionHandState,
	HandStage,
	HandState,
	InProgressHandState,
	TableTrumpSelectionHandState,
	type HandStateType,
} from './hand'
import { Trick } from './trick'

export enum GameStage {
	GameReady = 'Ready',
	GameInProgress = 'InProgress',
	GameFinished = 'Finished',
}

export class GameState {
	@IsString()
	roomId: string

	@Type(() => Map<PlayerId, string>)
	@Transform(enumKeyMap)
	players: Map<PlayerId, string>

	@Type(() => Map<TeamId, string[]>)
	@Transform(enumKeyMap)
	teams: Map<TeamId, string[]>

	@Type(() => HandState, {
		keepDiscriminatorProperty: true,
		discriminator: {
			property: 'state',
			subTypes: [
				{ value: InProgressHandState, name: HandStage.HandInProgress },
				{
					value: TableTrumpSelectionHandState,
					name: HandStage.TableTrumpSelection,
				},
				{
					value: FreeTrumpSelectionHandState,
					name: HandStage.FreeTrumpSelection,
				},
			],
		},
	})
	@IsOptional()
	@ValidateNested()
	hand?: HandStateType

	@IsInt()
	handNumber: number

	@IsEnum(GameStage)
	gameState: GameStage

	@Type(() => Map<TeamId, number>)
	@Transform(enumKeyMap)
	scores: Map<TeamId, number>

	@Type(() => Trick)
	@ValidateNested()
	@IsOptional()
	lastTrick?: Trick

	constructor(
		roomId: string,
		players: Map<PlayerId, string>,
		teams: Map<TeamId, string[]>,
		gameState: GameStage,
		scores: Map<TeamId, number>,
		handNumber: number,
		hand?: HandStateType,
		lastTrick?: Trick
	) {
		this.roomId = roomId
		this.players = players
		this.teams = teams
		this.hand = hand
		this.handNumber = handNumber
		this.gameState = gameState
		this.scores = scores
		this.lastTrick = lastTrick
	}
}
