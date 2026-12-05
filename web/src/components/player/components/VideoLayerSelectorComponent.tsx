import { ChangeEvent, useState } from "react";
import { ChartBarIcon } from "@heroicons/react/16/solid";
import { LayerEncoding } from "../functions/peerconnection";

interface QualityComponentProps {
	layers: LayerEncoding[];
	layerEndpoint: string;
	hasPacketLoss: boolean;
	currentLayer: string;
}

// "1080p" style name from the short side, so portrait streams are labelled the same way
const qualityName = (layer: LayerEncoding): string | undefined =>
	layer.width && layer.height ? `${Math.min(layer.width, layer.height)}p` : undefined

// Highest resolution first, layers with unknown resolution last
const sortLayers = (layers: LayerEncoding[]): LayerEncoding[] =>
	[...layers].sort((a, b) =>
		((b.width ?? 0) * (b.height ?? 0)) - ((a.width ?? 0) * (a.height ?? 0))
		|| a.encodingId.localeCompare(b.encodingId))

const layerLabels = (layers: LayerEncoding[]): Map<string, string> => {
	const nameCounts = new Map<string, number>()
	for (const layer of layers) {
		const name = qualityName(layer)
		if (name) {
			nameCounts.set(name, (nameCounts.get(name) ?? 0) + 1)
		}
	}

	return new Map(layers.map(layer => {
		const name = qualityName(layer)
		if (!name) {
			return [layer.encodingId, layer.encodingId]
		}

		// Disambiguate layers that share a resolution
		return [layer.encodingId, (nameCounts.get(name) ?? 0) > 1 ? `${name} (${layer.encodingId})` : name]
	}))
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

	const layers = sortLayers(props.layers)
	const labels = layerLabels(layers)
	const isCurrentLayerKnown = layers.some(layer => layer.encodingId === props.currentLayer)
	const currentLayer = isCurrentLayerKnown ? props.currentLayer : ''

	const layerList = layers.map(layer =>
		<option key={`layerEncodingId_${layer.encodingId}`} value={layer.encodingId}>{labels.get(layer.encodingId)}</option>)

	if (!isCurrentLayerKnown) {
		layerList.unshift(<option key="disabled" value="" disabled>Auto</option>)
	}

	return (
		<div className="h-full flex">
			<ChartBarIcon
				className={props.hasPacketLoss ? "text-orange-600" : "" + (layerList.length === 0 ? "opacity-25" : "")}
				onClick={() => setIsOpen((prev) => props.layers.length <= 1 ? false : !prev)} />

			{isOpen && (
				<select
					onChange={onLayerChange}
					value={currentLayer}
					className="
						absolute 
						right-0
						bottom-8
						w-50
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
