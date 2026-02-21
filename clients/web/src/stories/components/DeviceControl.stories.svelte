<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import DeviceControl from '../../lib/components/DeviceControl.svelte';
	import { fn } from 'storybook/test';

	const { Story } = defineMeta({
		title: 'Components/DeviceControl',
		component: DeviceControl,
		tags: ['autodocs'],
		args: {
			onMicToggle: fn(),
			onCameraToggle: fn()
		}
	});
</script>

<Story name="All Enabled" args={{ micEnabled: true, cameraEnabled: true }} />

<Story name="Microphone Muted" args={{ micEnabled: false, cameraEnabled: true }} />

<Story name="Camera Off" args={{ micEnabled: true, cameraEnabled: false }} />

<Story name="All Disabled" args={{ micEnabled: false, cameraEnabled: false }} />
