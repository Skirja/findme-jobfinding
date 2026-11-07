import { expect, test } from '@playwright/test';

// The raw HTML (no JavaScript) must already hold the page content and its meta tags.
const pages: { path: string; lang: 'id' | 'en'; text: string }[] = [
	{ path: '/', lang: 'id', text: 'Mulai kariermu dari magang pertama' },
	{
		path: '/en',
		lang: 'en',
		text: 'Start your career with your first internship'
	},
	{ path: '/about', lang: 'id', text: 'Tentang FINDME' },
	{ path: '/en/about', lang: 'en', text: 'About FINDME' },
	{ path: '/pricing', lang: 'id', text: 'Paket untuk pemberi kerja' },
	{ path: '/en/pricing', lang: 'en', text: 'Plans for employers' },
	{ path: '/help', lang: 'id', text: 'Pertanyaan yang sering diajukan' },
	{ path: '/en/help', lang: 'en', text: 'Frequently asked questions' },
	{ path: '/legal/terms', lang: 'id', text: 'Syarat dan Ketentuan' },
	{ path: '/en/legal/terms', lang: 'en', text: 'Terms of Service' },
	{ path: '/legal/privacy', lang: 'id', text: 'Kebijakan Privasi' },
	{ path: '/en/legal/privacy', lang: 'en', text: 'Privacy Policy' }
];

for (const p of pages) {
	test(`marketing page ${p.path} is prerendered HTML`, async ({ request }) => {
		const res = await request.get(p.path);
		expect(res.status()).toBe(200);
		const html = await res.text();
		expect(html).toContain(p.text);
		expect(html).toMatch(/<title>[^<]+<\/title>/);
		expect(html).toMatch(/<meta name="description" content="[^"]+"/);
		expect(html).toMatch(/<meta property="og:title" content="[^"]+"/);
		expect(html).toMatch(/<meta property="og:description" content="[^"]+"/);
		expect(html).toMatch(/<meta property="og:url" content="[^"]+"/);
		expect(html).toMatch(/<meta name="twitter:card" content="summary"/);
		expect(html).toMatch(/<link rel="canonical" href="[^"]+"/);
		expect(html).toContain(
			`<meta property="og:locale" content="${p.lang === 'id' ? 'id_ID' : 'en_US'}"`
		);
	});
}
