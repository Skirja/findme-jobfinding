<script lang="ts">
	import { onDestroy } from 'svelte';
	import { resolve } from '$app/paths';
	import TimerIcon from '@lucide/svelte/icons/timer';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';
	import { SubmitError } from '#lib/components/patterns/index.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { unsavedGuard } from '#lib/unsaved.svelte.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import AssessmentResultView from './AssessmentResultView.svelte';
	import { createClock } from './clock';
	import { assessmentErrorMessage, isSessionGone, isStartRefused } from './errors';
	import { assessmentTitle, startState } from './labels';
	import { createAssessmentsQuery, createStartAssessment, createSubmitAssessment } from './queries';
	import { submitBody, unansweredCount } from './schemas';
	import { forgetAnswers, loadAnswers, saveAnswers } from './storage';
	import {
		durationMinutes,
		formatCountdown,
		localDeadline,
		secondsLeft,
		timeAnnouncement,
		timeWarning,
		timeWarningText
	} from './timer';
	import type { Answers, AssessmentResult, AssessmentSession } from './types';

	/**
	 * One timed assessment (FR-632–FR-636): the intro states the duration, question count and
	 * pass score before an attempt is used (seeker-12); then start (or resume) the session,
	 * answer the multiple-choice questions against the server's time left, submit (automatically
	 * when the time runs out) and see the graded result. The answers of the open session are kept
	 * in the tab's sessionStorage, so a reload that resumes it restores them. While it runs,
	 * leaving asks first (seeker-02), the sticky timer never covers the focused question
	 * (seeker-01) and the time warnings are text plus a live region (seeker-20).
	 */
	let { assessmentId }: { assessmentId: string } = $props();

	const list = createAssessmentsQuery(() => null);
	const start = createStartAssessment();
	const submit = createSubmitAssessment();

	const assessment = $derived(list.data?.find((a) => a.id === assessmentId) ?? null);

	let session = $state.raw<AssessmentSession | null>(null);
	let result = $state.raw<AssessmentResult | null>(null);
	let answers = $state<Answers>({});
	const clock = createClock();
	let error = $state<string | null>(null);
	/** What the error's retry button does again, or null when retrying cannot help. */
	let retry = $state<'start' | 'submit' | null>(null);
	let confirmOpen = $state(false);
	/** The time ran out and the answers went out on their own (cleared when that submit fails). */
	let timeUp = $state(false);
	/** A start or submit request is on its way. */
	let starting = $state(false);
	let sending = $state(false);
	/**
	 * When the open session's time runs out on this device's clock: the time its response
	 * arrived plus the server's `remaining_seconds`, so the device clock's offset from the server
	 * does not count. Both the countdown and the automatic submission run from it.
	 */
	let deadline = $state<number | null>(null);
	/** Submits the answers when the session's time runs out. */
	let timer: ReturnType<typeof setTimeout> | undefined;
	/** The sticky bar with the timer, measured so a focused question stays clear of it. */
	let bar: HTMLElement | null = null;
	let barHeight = $state(0);

	const questions = $derived(session?.questions ?? []);
	const unanswered = $derived(unansweredCount(answers, questions));
	const answered = $derived(questions.length - unanswered);
	const remaining = $derived(deadline === null ? 0 : secondsLeft(deadline, clock.now));
	const phase = $derived(assessment ? startState(assessment, clock.now, list.dataUpdatedAt) : null);
	const warning = $derived(
		session && !timeUp ? timeWarning(remaining, session.time_limit_minutes * 60) : null
	);
	/** The line under the timer: the time-up note while sending, else the warning, if any. */
	const barNote = $derived(
		timeUp ? m.assess_time_up_sending() : warning ? timeWarningText(warning) : null
	);
	/** What the live region says; it changes only when the state of the time changes. */
	const announcement = $derived.by(() => {
		if (timeUp) return result ? m.assess_time_up() : m.assess_time_up_sending();
		return session ? timeAnnouncement(warning) : '';
	});

	// A running test is lost work: leaving asks first, since its time keeps running on the server.
	unsavedGuard(() => session !== null && result === null, {
		get message() {
			return m.assess_leave_body();
		}
	});

	onDestroy(() => {
		clearTimeout(timer);
		clearTimeout(pressEnd);
	});

	/** Tracks the sticky bar's height: the questions' scroll margin clears it. */
	function measureBar(node: HTMLElement) {
		bar = node;
		const observer = new ResizeObserver(() => {
			barHeight = node.getBoundingClientRect().height;
		});
		observer.observe(node);
		return () => {
			observer.disconnect();
			bar = null;
		};
	}

	/**
	 * A press on the questions is under way: from the pointer going down to the click it gives.
	 * A touch tap fires its focus after the pointer is up (pointerup, then mousedown, focus,
	 * click), so the press only ends at the click, or a moment after the release when no click
	 * follows (the finger moved off the control).
	 */
	let pressing = false;
	let pressEnd: ReturnType<typeof setTimeout> | undefined;
	const PRESS_CLICK_MS = 500;

	function pressStart() {
		clearTimeout(pressEnd);
		pressing = true;
	}

	function pressRelease() {
		clearTimeout(pressEnd);
		pressEnd = setTimeout(() => (pressing = false), PRESS_CLICK_MS);
	}

	function pressDone() {
		clearTimeout(pressEnd);
		pressing = false;
	}

	/**
	 * Keeps a focused question clear of the sticky bar (WCAG 2.4.11): when focus lands under the
	 * bar, the page scrolls so the whole question shows below it, or the focused control when the
	 * question is taller than the room left. Focus that a press gives is left alone when the
	 * pressed control is in view: scrolling between press and release would move the control
	 * from under the finger, and the release would pick nothing (found at 320 px, TC-UX-701).
	 */
	function keepClear(event: FocusEvent) {
		const target = event.target;
		if (!bar || !(target instanceof HTMLElement)) return;
		const below = bar.getBoundingClientRect().bottom + 8;
		if (pressing && target.getBoundingClientRect().top >= below) return;
		const question = target.closest<HTMLElement>('[data-question-id]');
		const room = window.innerHeight - below;
		const box = (
			question && question.getBoundingClientRect().height <= room ? question : target
		).getBoundingClientRect();
		if (box.top >= below && target.getBoundingClientRect().top >= below) return;
		window.scrollBy({ top: box.top - below, behavior: 'instant' });
	}

	/** Arms the deadline of a session: at zero the answers so far are submitted. */
	function arm(s: AssessmentSession, at: number) {
		clearTimeout(timer);
		timer = setTimeout(
			() => {
				if (session?.session_id !== s.session_id || sending) return;
				if (Date.now() < at) {
					arm(s, at);
					return;
				}
				timeUp = true;
				void send();
			},
			Math.max(at - Date.now(), 0)
		);
	}

	/** Closes the session on this page: no countdown, no automatic submission, no saved answers. */
	function close(s: AssessmentSession) {
		session = null;
		deadline = null;
		clearTimeout(timer);
		forgetAnswers(s.session_id);
	}

	async function begin() {
		if (starting) return;
		error = null;
		retry = null;
		result = null;
		timeUp = false;
		starting = true;
		try {
			const s = await start.mutateAsync(assessmentId);
			const at = localDeadline(s.remaining_seconds, s.time_limit_minutes, Date.now());
			answers = loadAnswers(s.session_id, s.questions);
			session = s;
			deadline = at;
			arm(s, at);
		} catch (err) {
			error = assessmentErrorMessage(err);
			retry = isStartRefused(err) ? null : 'start';
		} finally {
			starting = false;
		}
	}

	async function send() {
		const s = session;
		if (!s || sending) return;
		confirmOpen = false;
		error = null;
		retry = null;
		sending = true;
		try {
			const body = submitBody(s.session_id, answers, s.questions);
			result = await submit.mutateAsync({
				assessmentId,
				sessionId: body.session_id,
				answers: body.answers
			});
			close(s);
		} catch (err) {
			// The answers did not go out: the page never claims they did (seeker-10).
			timeUp = false;
			error = assessmentErrorMessage(err);
			if (isSessionGone(err)) close(s);
			else retry = 'submit';
		} finally {
			sending = false;
		}
	}

	function askSubmit() {
		if (unanswered > 0) confirmOpen = true;
		else void send();
	}

	function again() {
		if (retry === 'start') void begin();
		else if (retry === 'submit') void send();
	}

	function choose(questionId: string, value: string) {
		answers[questionId] = Number(value);
		if (session) saveAnswers(session.session_id, answers);
	}
</script>

<svelte:head>
	<title>{assessment ? assessmentTitle(assessment.title) : m.assess_title()} | FINDME</title>
</svelte:head>

{#snippet failure()}
	{#if error}
		<div class="flex flex-col gap-2" data-testid="assess-error">
			<SubmitError message={error} />
			{#if retry}
				<Button
					variant="outline"
					class="self-start max-sm:min-h-11"
					disabled={starting || sending}
					onclick={again}
					data-testid="assess-error-retry"
				>
					{m.assess_try_again()}
				</Button>
			{/if}
		</div>
	{/if}
{/snippet}

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6" style:--assess-bar-h={`${barHeight}px`}>
	<PageHeader
		title={assessment ? assessmentTitle(assessment.title) : m.assess_title()}
		back={{ href: backHref('/seeker/assessments'), label: m.assess_back() }}
	/>

	<!-- Time warnings and the time-up outcome, for screen readers (seeker-10, seeker-20). -->
	<p class="sr-only" aria-live="polite" data-testid="assess-live">{announcement}</p>

	{#if list.isPending}
		<Loading variant="list" rows={4} />
	{:else if list.isError}
		<ErrorState title={assessmentErrorMessage(list.error)} retry={() => list.refetch()} />
	{:else if !assessment}
		<Empty title={m.assess_not_found()} description={m.assess_not_found_body()}>
			{#snippet action()}
				<a
					href={resolve(localized('/seeker/assessments'))}
					class={buttonVariants({ variant: 'outline' })}>{m.assess_back()}</a
				>
			{/snippet}
		</Empty>
	{:else if result}
		{#if timeUp}
			<p class="text-body-lg font-medium" data-testid="assess-time-up">{m.assess_time_up()}</p>
		{/if}
		<AssessmentResultView {result} onRetry={() => void begin()} />
		{@render failure()}
	{:else if session}
		<div
			{@attach measureBar}
			class="sticky top-(--header-h) z-10 flex flex-col gap-2 rounded-shape-lg border border-outline-variant bg-surface p-3 shadow-e1"
			data-testid="assess-bar"
		>
			<div class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1">
				<span class="text-body-md text-on-surface-variant" data-testid="assess-progress"
					>{m.assess_progress({ answered, total: questions.length })}</span
				>
				<span
					class={[
						'flex items-center gap-1 font-mono text-title-lg tabular-nums',
						warning === 'last_minute' || timeUp ? 'text-destructive' : 'text-on-surface'
					]}
					role="timer"
					aria-label={`${m.assess_time_left()} ${formatCountdown(remaining)}`}
					data-testid="assess-timer"
				>
					<TimerIcon class="size-4" aria-hidden="true" />{formatCountdown(remaining)}
				</span>
			</div>
			{#if barNote}
				<p
					class={[
						'flex items-start gap-2 rounded-shape-sm px-2 py-1 text-label-lg',
						warning === 'five_minutes'
							? 'bg-warning-container text-on-warning-container'
							: 'bg-error-container text-on-error-container'
					]}
					data-testid="assess-time-warning"
				>
					<TriangleAlertIcon class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
					<span class="min-w-0">{barNote}</span>
				</p>
			{/if}
			<Progress
				value={answered}
				max={questions.length || 1}
				aria-label={m.assess_progress({ answered, total: questions.length })}
			/>
		</div>

		<ol
			class="flex flex-col gap-4"
			onpointerdowncapture={pressStart}
			onpointerupcapture={pressRelease}
			onclickcapture={pressDone}
			onpointercancelcapture={pressDone}
			onkeydowncapture={pressDone}
			onfocusin={keepClear}
		>
			{#each questions as q, i (q.id)}
				<li
					class="scroll-mt-[calc(var(--assess-bar-h,0px)+1rem)] rounded-shape-lg border border-outline-variant p-4"
					data-testid="assess-question"
					data-question-id={q.id}
				>
					<fieldset class="flex flex-col gap-3" disabled={sending}>
						<legend class="mb-3 flex flex-col gap-1">
							<span class="text-label-md text-on-surface-variant"
								>{m.assess_question_n({ n: i + 1, total: questions.length })}</span
							>
							<span class="font-medium break-words whitespace-pre-line">{q.question}</span>
						</legend>
						<RadioGroup.Root
							value={answers[q.id] === undefined ? '' : String(answers[q.id])}
							onValueChange={(v) => choose(q.id, v)}
							disabled={sending}
						>
							{#each q.options as option, j (j)}
								<div class="flex items-start gap-3 rounded-shape-sm px-1 py-1.5">
									<RadioGroup.Item
										value={String(j)}
										id={`${q.id}-${j}`}
										class="mt-0.5"
										data-testid="assess-option"
									/>
									<Label for={`${q.id}-${j}`} class="leading-snug font-normal break-words"
										>{option}</Label
									>
								</div>
							{/each}
						</RadioGroup.Root>
					</fieldset>
				</li>
			{/each}
		</ol>

		<!-- A failed submit is reported right by the button (seeker-11). -->
		<div class="flex flex-col gap-3" data-testid="assess-submit-area">
			{@render failure()}
			<Button
				class="self-stretch max-sm:min-h-11 sm:self-end"
				disabled={sending}
				onclick={askSubmit}
				data-testid="assess-submit"
			>
				{sending ? m.assess_submitting() : m.assess_submit()}
			</Button>
		</div>
	{:else}
		<div
			class="flex flex-col gap-4 rounded-shape-xl border border-outline-variant p-6"
			data-testid="assess-intro"
		>
			<section class="flex flex-col gap-3" aria-labelledby="assess-meta-title">
				<h2 id="assess-meta-title" class="text-title-md">{m.assess_meta_title()}</h2>
				<dl class="grid grid-cols-1 gap-3 min-[360px]:grid-cols-3" data-testid="assess-meta">
					<div
						class="flex flex-col gap-0.5 rounded-shape-md bg-surface-container-low p-3"
						data-testid="assess-meta-duration"
					>
						<dt class="text-label-md text-on-surface-variant">{m.assess_meta_duration_label()}</dt>
						<dd class="text-title-md tabular-nums">
							{m.assess_meta_duration({ minutes: durationMinutes(assessment.duration_seconds) })}
						</dd>
					</div>
					<div
						class="flex flex-col gap-0.5 rounded-shape-md bg-surface-container-low p-3"
						data-testid="assess-meta-questions"
					>
						<dt class="text-label-md text-on-surface-variant">
							{m.assess_meta_questions_label()}
						</dt>
						<dd class="text-title-md tabular-nums">{assessment.question_count}</dd>
					</div>
					<div
						class="flex flex-col gap-0.5 rounded-shape-md bg-surface-container-low p-3"
						data-testid="assess-meta-pass"
					>
						<dt class="text-label-md text-on-surface-variant">{m.assess_meta_pass_label()}</dt>
						<dd class="text-title-md tabular-nums">
							{m.assess_meta_pass({ score: assessment.pass_score })}
						</dd>
					</div>
				</dl>
			</section>
			<p class="text-body-md text-on-surface-variant" data-testid="assess-attempts">
				{m.assess_attempts({ used: assessment.attempts_used, max: assessment.max_attempts })}
				{#if assessment.best_score !== null}
					· {m.assess_best_score({ score: assessment.best_score })}
				{/if}
			</p>
			{#if phase === 'passed'}
				<p>{m.assess_intro_passed()}</p>
			{:else if phase === 'exhausted'}
				<p>{m.assess_intro_exhausted()}</p>
			{:else}
				<p>{m.assess_intro({ max: assessment.max_attempts })}</p>
				<p class="text-body-md text-on-surface-variant">{m.assess_intro_pass()}</p>
			{/if}
			{@render failure()}
			<Button
				class="self-start max-sm:min-h-11"
				disabled={starting || phase === 'passed' || phase === 'exhausted'}
				onclick={() => void begin()}
				data-testid="assess-start"
			>
				{#if starting}
					{m.assess_starting()}
				{:else if phase === 'passed'}
					{m.assess_passed()}
				{:else if phase === 'exhausted'}
					{m.assess_exhausted()}
				{:else if phase === 'resume'}
					{m.assess_resume()}
				{:else}
					{m.assess_start()}
				{/if}
			</Button>
		</div>
	{/if}
</div>

<Dialog.Root bind:open={confirmOpen}>
	<Dialog.Content data-testid="assess-confirm-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.assess_confirm_title()}</Dialog.Title>
			<Dialog.Description>{m.assess_confirm_body({ count: unanswered })}</Dialog.Description>
		</Dialog.Header>
		<Dialog.Footer>
			<Dialog.Close class={buttonVariants({ variant: 'outline' })}
				>{m.assess_confirm_cancel()}</Dialog.Close
			>
			<Button disabled={sending} onclick={() => void send()} data-testid="assess-confirm-submit">
				{m.assess_confirm_submit()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
