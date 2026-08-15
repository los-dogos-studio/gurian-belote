import {
	plainToInstance,
	type TransformFnParams,
	type ClassConstructor,
} from 'class-transformer'

export const enumKeyMap = <T, U>(value: TransformFnParams) => {
	const map = new Map<T, U>()
	value.value.forEach((v: U, k: string) => {
		const intKey = parseInt(k, 10)
		if (!isNaN(intKey)) {
			map.set(intKey as unknown as T, v)
		} else {
			console.warn(`Invalid key: ${k}`)
		}
	})
	return map
}

export const enumKeyMapToClassValue =
	<T, U>(type: ClassConstructor<U>) =>
	(value: TransformFnParams) => {
		const map = new Map<T, U>()
		value.value.forEach((v: U, k: string) => {
			const intKey = parseInt(k, 10)
			if (!isNaN(intKey)) {
				const item = v instanceof Map ? Object.fromEntries(v) : v
				map.set(intKey as unknown as T, plainToInstance(type, item))
			} else {
				console.warn(`Invalid key: ${k}`)
			}
		})
		return map
	}

export const enumKeyMapToClassArrayValue =
	<T, U>(type: ClassConstructor<U>) =>
	(value: TransformFnParams) => {
		const map = new Map<T, U[]>()
		value.value.forEach((v: U[], k: string) => {
			const intKey = parseInt(k, 10)
			if (!isNaN(intKey)) {
				map.set(
					intKey as unknown as T,
					v.map((item) => {
						const raw =
							item instanceof Map
								? Object.fromEntries(item)
								: item
						return plainToInstance(type, raw)
					})
				)
			} else {
				console.warn(`Invalid key: ${k}`)
			}
		})
		return map
	}
