export function activate(event: KeyboardEvent & { currentTarget: HTMLElement }) {
	if (event.target !== event.currentTarget || event.repeat) return;
	if (event.key === 'Enter' || event.key === ' ') {
		event.preventDefault();
		event.currentTarget.click();
	}
}

// Only the topmost overlay handles Escape. Restore focus when it closes.
const overlays: HTMLElement[] = [];

export function dismiss(node: HTMLElement, close: () => void) {
	const previous = document.activeElement;
	overlays.push(node);
	function backdrop(event: MouseEvent) {
		if (event.target === node) close();
	}
	function escape(event: KeyboardEvent) {
		if (event.key === 'Escape' && overlays[overlays.length - 1] === node) close();
	}
	node.addEventListener('click', backdrop);
	window.addEventListener('keydown', escape);
	queueMicrotask(() => node.querySelector<HTMLElement>('button:not([disabled])')?.focus());
	return {
		destroy() {
			node.removeEventListener('click', backdrop);
			window.removeEventListener('keydown', escape);
			overlays.splice(overlays.indexOf(node), 1);
			if (previous instanceof HTMLElement && previous.isConnected) previous.focus();
		}
	};
}
