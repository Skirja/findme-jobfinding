// TC-NFR-104: WebSocket basic concurrency. 250 seekers of the perf dataset hold a /ws
// connection each (one-time ticket, FR-415), and their 50 employers listen. Every seeker
// sends a text message every 2 s for 2 minutes in its perf conversation (FR-404); the
// latency is the time from the send to the sender's own `message` frame carrying its
// request_id (stored and fanned out). Expected: p95 < 100 ms, every connection opens,
// every sent message comes back (none lost), no error frame, and the employers receive
// the messages.
// Pacing stays under the chat limit of 60 frames/min per user.
import http from 'k6/http';
import ws from 'k6/ws';
import { check, fail } from 'k6';
import exec from 'k6/execution';
import { Counter, Rate, Trend } from 'k6/metrics';
import { API, BASE, auth, employerPool, expectStatus, seekerPool } from './lib/common.js';

const SEEKERS = Number(__ENV.PERF_WS_SEEKERS || 250);
const DURATION_MS = Number(__ENV.PERF_WS_DURATION_MS || 120000);
const ORIGIN = __ENV.PERF_ORIGIN || 'http://localhost:5173';
const WS_BASE = BASE.replace(/^http/, 'ws');

const latency = new Trend('ws_message_latency', true);
const errors = new Counter('ws_error_frames');
const received = new Counter('ws_employer_messages');
// Messages whose own `message` frame never came back before the socket closed.
const unanswered = new Counter('ws_unanswered_messages');
const upgraded = new Rate('ws_upgrades');

export const options = {
	scenarios: {
		seekers: {
			executor: 'per-vu-iterations',
			vus: SEEKERS,
			iterations: 1,
			maxDuration: '5m',
			exec: 'seeker'
		},
		employers: {
			executor: 'per-vu-iterations',
			vus: 50,
			iterations: 1,
			maxDuration: '5m',
			exec: 'employer'
		}
	},
	thresholds: {
		ws_message_latency: ['p(95)<100'],
		ws_error_frames: ['count<1'],
		ws_employer_messages: ['count>0'],
		ws_unanswered_messages: ['count<1'],
		ws_upgrades: ['rate==1'],
		checks: ['rate>0.99']
	}
};

const conversation = (i) => `0199ffff-0005-7000-8000-${String(i).padStart(12, '0')}`;

export function setup() {
	if (!__ENV.PERF_TOKENS) fail('ws.js needs the perf dataset and PERF_TOKENS (see ADR-0035)');
	if (seekerPool({}).length < SEEKERS) fail(`ws.js needs ${SEEKERS} perf seekers`);
	return {};
}

function ticket(token) {
	const res = http.post(`${API}/chat/ws-ticket`, null, {
		// Chat binds the ticket to the request Origin and refuses an empty or unlisted one
		// (FR-415, API §7.1 "Bearer + allowed Origin"); the upgrade must then use the same Origin.
		headers: auth(token, { Origin: ORIGIN }),
		tags: { kind: 'ws-ticket' }
	});
	expectStatus(res, 200, 'ws ticket');
	return res.json('data.ticket');
}

function connect(token, onOpen) {
	const t = ticket(token);
	const res = ws.connect(
		`${WS_BASE}/ws?ticket=${encodeURIComponent(t)}`,
		{ headers: { Origin: ORIGIN } },
		onOpen
	);
	const ok = Boolean(res && res.status === 101);
	upgraded.add(ok);
	check(res, { 'ws upgrade 101': () => ok });
}

export function seeker(data) {
	// One iteration per VU: iterationInTest numbers the seekers 0..SEEKERS-1.
	const i = exec.scenario.iterationInTest;
	const me = seekerPool(data)[i];
	const conv = conversation(i + 1);
	const sentAt = {};
	let seq = 0;
	let sending = true;
	connect(me.token, (socket) => {
		socket.on('message', (raw) => {
			const frame = JSON.parse(raw);
			if (frame.type === 'error') errors.add(1);
			if (frame.type === 'message' && frame.request_id && sentAt[frame.request_id]) {
				latency.add(Date.now() - sentAt[frame.request_id]);
				delete sentAt[frame.request_id];
			}
		});
		socket.setInterval(() => {
			if (!sending) return;
			seq += 1;
			const id = `perf-${i}-${seq}`;
			sentAt[id] = Date.now();
			socket.send(
				JSON.stringify({
					type: 'message',
					request_id: id,
					data: { conversation_id: conv, type: 'text', content: `perf message ${seq}` }
				})
			);
		}, 2000);
		socket.setInterval(() => socket.send(JSON.stringify({ type: 'ping', data: {} })), 15000);
		// Stop sending 5 s before the close so the last echoes can arrive; what is still
		// unanswered at the close was lost.
		socket.setTimeout(() => (sending = false), DURATION_MS - 5000);
		socket.setTimeout(() => socket.close(), DURATION_MS);
		socket.on('close', () => unanswered.add(Object.keys(sentAt).length));
	});
}

export function employer(data) {
	const pool = employerPool(data);
	const me = pool[exec.scenario.iterationInTest % pool.length];
	connect(me.token, (socket) => {
		socket.on('message', (raw) => {
			const frame = JSON.parse(raw);
			if (frame.type === 'error') errors.add(1);
			if (frame.type === 'message') received.add(1);
		});
		socket.setInterval(() => socket.send(JSON.stringify({ type: 'ping', data: {} })), 15000);
		socket.setTimeout(() => socket.close(), DURATION_MS + 5000);
	});
}
