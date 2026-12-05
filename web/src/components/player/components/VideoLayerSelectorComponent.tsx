import { ChangeEvent, useState } from "react";
import { ChartBarIcon } from "@heroicons/react/16/solid";
import { LayerEncoding } from "../functions/peerconnection";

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
	const [isOpen, setIsOpen] = useState<boolean>(false);

	const onLayerChange = (event: ChangeEvent<HTMLSelectElement>) => {
		fetch(props.layerEndpoint, {
			method: 'POST',
			body: JSON.stringify({ mediaId: videoMediaId, encodingId: event.target.value }),
			headers: {
				'Content-Type': 'application/json'
			}
		}).catch((err) => console.error("VideoLayerSelectorComponent.onLayerChange", err))
		setIsOpen(false)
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
	const layerList = [
		<option key="layerEncodingId_auto" value="">Auto</option>,
		...props.layers.map((layer, index) =>
			<option key={`layerEncodingId_${layer.encodingId}`} value={layer.encodingId}>{getLayerLabel(layer, index)}</option>)
	]

	return (
		<div className="h-full flex">
			<ChartBarIcon
				className={props.hasPacketLoss ? "text-orange-600" : "" + (props.layers.length === 0 ? "opacity-25" : "")}
				onClick={() => setIsOpen((prev) => props.layers.length <= 1 ? false : !prev)} />

			{isOpen && (
				<select
					onChange={onLayerChange}
					value={currentLayer}
					className="
						absolute
						right-0
						bottom-8
						min-w-50
						appearance-none
						border
						py-2
						px-3
						leading-tight
						focus:outline-hidden
						focus:shadow-outline
						bg-gray-700
						border-gray-700
						text-white
						rounded-sm
						shadow-md
						placeholder-gray-200">
					{
						layerList
					}
				</select>
			)}
		</div>
	)
}

export default VideoLayerSelectorComponent
