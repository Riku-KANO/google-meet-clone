import ErrorPage from '../../routes/+error.svelte';

const meta = {
	title: 'Pages/Error',
	component: ErrorPage as any,
	tags: ['autodocs'],
	parameters: {
		layout: 'fullscreen'
	}
};

export default meta;

// Mocking the SvelteKit $page store/state for different HTTP statuses

export const NotFound = {
	name: '404 Not Found',
	args: {
		status: 404,
		errorContext: { message: 'Not found' }
	}
};

export const Forbidden = {
	name: '403 Forbidden',
	args: {
		status: 403,
		errorContext: { message: 'Forbidden' }
	}
};

export const NetworkError = {
	name: 'Network Error',
	args: {
		status: 500,
		errorContext: { message: 'Network fetch failed' }
	}
};

export const GenericServerError = {
	name: 'Generic 500',
	args: {
		status: 500,
		errorContext: { message: 'Unknown sever exception.' }
	}
};
