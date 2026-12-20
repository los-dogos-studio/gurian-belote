import type { ReactNode } from 'react'

interface BottomRightOverlayProps {
	children: ReactNode
	className?: string
}

export const BottomRightOverlay = ({
	children,
	className = '',
}: BottomRightOverlayProps) => {
	return (
		<div
			className={`fixed bottom-4 right-4 z-30 flex items-center justify-end gap-2 ${className}`}
		>
			{children}
		</div>
	)
}

export default BottomRightOverlay
