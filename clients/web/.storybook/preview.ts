import type { Preview } from '@storybook/sveltekit';
import '../src/routes/layout.css';
import { setLocale, locales } from '../src/lib/paraglide/runtime';

type AvailableLanguageTag = (typeof locales)[number];

let lastLocale: string | undefined = undefined;

/**
 * A custom Storybook Decorator that reacts to changes in the Storybook
 * Global Types (toolbar) and translates our Paraglide current Locale.
 */
const withI18n = (Story: any, context: any) => {
	const currentLocale = context.globals.locale as AvailableLanguageTag;

	if (currentLocale) {
		if (lastLocale !== currentLocale) {
			try {
				setLocale(currentLocale, { reload: false });

				if (lastLocale !== undefined) {
					// If the locale changed after initial load, force an iframe refresh
					// so Paraglide's non-reactive message functions re-evaluate and render.
					window.location.reload();
				}
				lastLocale = currentLocale;
			} catch (e) {
				console.error('[Storybook] Failed to set locale:', e);
			}
		}
	}
	return Story();
};

const preview: Preview = {
	globalTypes: {
		locale: {
			description: 'Internationalization locale',
			defaultValue: 'en',
			toolbar: {
				icon: 'globe',
				items: [
					{ value: 'en', right: '🇺🇸', title: 'English' },
					{ value: 'es', right: '🇪🇸', title: 'Español' },
					{ value: 'ja', right: '🇯🇵', title: '日本語' }
				]
			}
		}
	},
	decorators: [withI18n],
	parameters: {
		controls: {
			matchers: {
				color: /(background|color)$/i,
				date: /Date$/i
			}
		}
	}
};

export default preview;
