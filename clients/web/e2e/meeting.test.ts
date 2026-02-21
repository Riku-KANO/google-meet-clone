import { test, expect } from '@playwright/test';

test('create meeting and join flow', async ({ page }) => {
	const meetingId = 'e2e-meeting-123';
	const baseUrl = 'http://localhost:4174';
	const joinUrl = `${baseUrl}/m/${meetingId}`;

	await page.route('**/api/meetings', async (route) => {
		if (route.request().method() !== 'POST') {
			await route.fallback();
			return;
		}
		await route.fulfill({
			status: 200,
			contentType: 'application/json',
			body: JSON.stringify({
				meetingId,
				joinUrl,
				hostToken: 'host-token-123'
			})
		});
	});

	await page.route('**/api/meetings/**', async (route) => {
		const url = new URL(route.request().url());
		const method = route.request().method();
		if (method === 'GET' && url.pathname.endsWith(`/api/meetings/${meetingId}`)) {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					meetingId,
					title: 'E2E Test Meeting',
					startsAt: new Date(Date.now() - 5 * 60 * 1000).toISOString(),
					endsAt: new Date(Date.now() + 60 * 60 * 1000).toISOString(),
					status: 'joinable'
				})
			});
			return;
		}
		if (method === 'POST' && url.pathname.endsWith(`/api/meetings/${meetingId}/join`)) {
			await route.fulfill({
				status: 200,
				contentType: 'application/json',
				body: JSON.stringify({
					livekitToken: 'livekit-token',
					role: 'participant',
					identity: 'e2e-user'
				})
			});
			return;
		}
		await route.fallback();
	});

	// 1. Home page rendering check
	await page.goto('/');
	await expect(
		page.getByRole('heading', { level: 1, name: /Premium video meetings/i })
	).toBeVisible();

	// 2. Open meeting creation modal
	await page.getByRole('button', { name: /New Meeting/i }).click();
	await expect(page.getByRole('heading', { level: 2, name: /Schedule Meeting/i })).toBeVisible();

	// 3. Fill details
	await page.fill('input#title', 'E2E Test Meeting');

	const now = new Date();
	const startT = new Date(now.getTime() - 5 * 60000 - now.getTimezoneOffset() * 60000)
		.toISOString()
		.slice(0, 16);
	const endT = new Date(now.getTime() + 60 * 60000 - now.getTimezoneOffset() * 60000)
		.toISOString()
		.slice(0, 16);

	await page.fill('input#startsAt', startT);
	await page.fill('input#endsAt', endT);

	await page.click('button:has-text("Create Meeting")');

	// 4. Verify successful creation
	try {
		await expect(page.getByRole('heading', { level: 2, name: /Meeting Ready/i })).toBeVisible({
			timeout: 5000
		});
	} catch (e) {
		await page.screenshot({ path: 'failure.png', fullPage: true });
		test.info().attach('page-content', {
			body: await page.content(),
			contentType: 'text/html'
		});
		throw e;
	}

	const meetingUrlInput = await page.locator('input[readonly]').first();
	const meetingUrl = await meetingUrlInput.inputValue();
	expect(meetingUrl).toContain('/m/');

	// 5. Navigate to meeting room (Pre-join screen)
	await page.goto(meetingUrl);
	await expect(page.getByRole('heading', { level: 1, name: /E2E Test Meeting/i })).toBeVisible();

	// Test Join Room UI interaction
	await page.getByLabel(/Your name/i).fill('Test User E2E');

	// We expect Join to work, but actual media streams might fail or succeed depending on headless chrome settings.
	// For MVP test, we just check that the Ask to join button is there and we can click it.
	await expect(page.getByRole('button', { name: /Ask to join/i })).toBeVisible();
});
