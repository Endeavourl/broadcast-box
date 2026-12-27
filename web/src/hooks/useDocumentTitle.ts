import { useEffect } from "react";

export const DEFAULT_DOCUMENT_TITLE = "Broadcast Box";

export const useDocumentTitle = (subtitle?: string) => {
	useEffect(() => {
		const trimmedSubtitle = subtitle?.trim();

		document.title = trimmedSubtitle
			? `${trimmedSubtitle} - ${DEFAULT_DOCUMENT_TITLE}`
			: DEFAULT_DOCUMENT_TITLE;

		return () => {
			document.title = DEFAULT_DOCUMENT_TITLE;
		};
	}, [subtitle]);
};