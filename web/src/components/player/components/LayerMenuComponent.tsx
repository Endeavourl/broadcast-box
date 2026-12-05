import { ReactNode, useEffect, useRef, useState } from "react";

export interface LayerMenuOption {
	value: string;
	label: string;
}

interface LayerMenuComponentProps {
	icon: (toggleMenu: () => void) => ReactNode;
	ariaLabel: string;
	options: LayerMenuOption[];
	selectedValue: string;
	isDisabled: boolean;
	onSelect: (value: string) => void;
}

// Icon that opens a list of layer options above the player control bar on a single click.
const LayerMenuComponent = (props: LayerMenuComponentProps) => {
	const [isOpen, setIsOpen] = useState<boolean>(false);
	const containerRef = useRef<HTMLDivElement>(null);

	useEffect(() => {
		if (!isOpen) {
			return
		}

		const onPointerDown = (event: PointerEvent) => {
			if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
				setIsOpen(false)
			}
		}
		const onKeyDown = (event: KeyboardEvent) => {
			if (event.key === "Escape") {
				setIsOpen(false)
			}
		}

		document.addEventListener("pointerdown", onPointerDown)
		document.addEventListener("keydown", onKeyDown)
		return () => {
			document.removeEventListener("pointerdown", onPointerDown)
			document.removeEventListener("keydown", onKeyDown)
		}
	}, [isOpen])

	const toggleMenu = () => setIsOpen((prev) => props.isDisabled ? false : !prev)

	return (
		<div ref={containerRef} className="h-full flex">
			{props.icon(toggleMenu)}

			{isOpen && !props.isDisabled && (
				<ul
					role="listbox"
					aria-label={props.ariaLabel}
					className="
						absolute
						right-0
						bottom-8
						min-w-50
						py-1
						bg-gray-700
						text-white
						rounded-sm
						shadow-md">
					{props.options.map((option) => {
						const isSelected = option.value === props.selectedValue
						return (
							<li
								key={`layerOption_${option.value || "auto"}`}
								role="option"
								aria-selected={isSelected}
								onClick={() => {
									props.onSelect(option.value)
									setIsOpen(false)
								}}
								className={`
									px-3
									py-1.5
									leading-tight
									whitespace-nowrap
									cursor-pointer
									hover:bg-gray-600
									${isSelected ? "bg-blue-900 font-semibold" : ""}`}>
								{option.label}
							</li>
						)
					})}
				</ul>
			)}
		</div>
	)
}

export default LayerMenuComponent
