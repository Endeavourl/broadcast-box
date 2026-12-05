import { ChartBarIcon } from "@heroicons/react/16/solid";
import { LayerEncoding } from "../functions/peerconnection";
import LayerMenuComponent, { LayerMenuOption } from "./LayerMenuComponent";

interface QualityComponentProps {
	layers: LayerEncoding[];
	// Height of the video currently playing; only known for the current layer
	currentHeight?: number;
	layerEndpoint: string;
	hasPacketLoss: boolean;
	currentLayer: string;
}

// The server lists layers in simulcast order, best quality first
const getRankName = (index: number, count: number): string => {
	if (index === 0) return "High"
	if (index === count - 1) return "Low"
	return "Medium"
}

const formatBitrate = (bytesPerSecond: number): string => {
	const bitsPerSecond = bytesPerSecond * 8
	if (bitsPerSecond >= 1_000_000) {
		return `${(bitsPerSecond / 1_000_000).toFixed(1)} Mbps`
	}
	return `${Math.round(bitsPerSecond / 1_000)} kbps`
}

const VideoLayerSelectorComponent = (props: QualityComponentProps) => {
	const videoMediaId = "1"

	const onLayerSelect = (encodingId: string) => {
		fetch(props.layerEndpoint, {
			method: 'POST',
			body: JSON.stringify({ mediaId: videoMediaId, encodingId }),
			headers: {
				'Content-Type': 'application/json'
			}
		}).catch((err) => console.error("VideoLayerSelectorComponent.onLayerSelect", err))
	}

	const getLayerLabel = (layer: LayerEncoding, index: number): string => {
		const height = layer.encodingId === props.currentLayer ? props.currentHeight : undefined
		return [
			getRankName(index, props.layers.length),
			height ? `${height}p` : undefined,
			layer.bitrate ? formatBitrate(layer.bitrate) : undefined,
		].filter((part) => part !== undefined).join(" · ")
	}

	const currentLayer = props.layers.some((layer) => layer.encodingId === props.currentLayer) ? props.currentLayer : ''
	const options: LayerMenuOption[] = [
		{ value: '', label: 'Auto' },
		...props.layers.map((layer, index) => ({ value: layer.encodingId, label: getLayerLabel(layer, index) })),
	]

	return (
		<LayerMenuComponent
			ariaLabel="Video quality"
			options={options}
			selectedValue={currentLayer}
			isDisabled={props.layers.length <= 1}
			onSelect={onLayerSelect}
			icon={(toggleMenu) => (
				<ChartBarIcon
					className={props.hasPacketLoss ? "text-orange-600" : "" + (props.layers.length === 0 ? "opacity-25" : "")}
					onClick={toggleMenu} />
			)} />
	)
}

export default VideoLayerSelectorComponent
