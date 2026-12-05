import { MusicalNoteIcon } from "@heroicons/react/20/solid";
import LayerMenuComponent, { LayerMenuOption } from "./LayerMenuComponent";

interface QualityComponentProps {
	layers: string[];
	layerEndpoint: string;
	hasPacketLoss: boolean;
	currentLayer: string;
}

const AudioLayerSelectorComponent = (props: QualityComponentProps) => {
	const audioMediaId = "2"

	const onLayerSelect = (encodingId: string) => {
		fetch(props.layerEndpoint, {
			method: 'POST',
			body: JSON.stringify({ mediaId: audioMediaId, encodingId }),
			headers: {
				'Content-Type': 'application/json'
			}
		}).catch((err) => console.error("AudioLayerSelectorComponent.onLayerSelect", err))
	}

	const currentLayer = props.layers.includes(props.currentLayer) ? props.currentLayer : ''
	const options: LayerMenuOption[] = [
		{ value: '', label: 'Auto' },
		...props.layers.map((layer) => ({ value: layer, label: layer })),
	]

	return (
		<LayerMenuComponent
			ariaLabel="Audio track"
			options={options}
			selectedValue={currentLayer}
			isDisabled={props.layers.length <= 1}
			onSelect={onLayerSelect}
			icon={(toggleMenu) => (
				<MusicalNoteIcon
					className={props.hasPacketLoss ? "text-orange-600" : ""}
					onClick={toggleMenu} />
			)} />
	)
}

export default AudioLayerSelectorComponent
