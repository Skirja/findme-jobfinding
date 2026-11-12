<script lang="ts">
	import { onDestroy } from 'svelte';
	import { resolve } from '$app/paths';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import TimerIcon from '@lucide/svelte/icons/timer';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import AssessmentResultView from './AssessmentResultView.svelte';
	import { createClock } from './clock';
	import { assessmentErrorMessage, isSessionGone, isStartRefused } from './errors';
	import { assessmentTitle, startState } from './labels';
	import { createAssessmentsQuery, createStartAssessment, createSubmitAssessment } from './queries';
	import { submitBody, unansweredCount } from './schemas';
	import { forgetAnswers, loadAnswers, saveAnswers } from './storage';
	import { formatCountdown, localDeadline, secondsLeft } from './timer';
	import type { Answers, AssessmentResult, AssessmentSession } from './types';

	/**
	 * One timed assessment (FR-632–FR-636): start (or resume) the session, answer the
	 * multiple-choice questions against the server's time left, submit (automatically when the
	 * time runs out) and see the graded result. The answers of the open session are kept in the
	 * tab's sessionStorage, so a reload that resumes it restores them.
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
	let timeUp = $state(false);
	/**
	 * When the open session's time runs out on this device's clock: the time its response
	 * arrived plus the server's `remaining_seconds`, so the device clock's offset from the server
	 * does not count. Both the countdown and the automatic submission run from it.
	 */
	let deadline = $state<number | null>(null);
	/** Submits the answers when the session's time runs out. */
	let timer: ReturnType<typeof setTimeout> | undefined;

	const questions = $derived(session?.questions ?? []);
	const unanswered = $derived(unansweredCount(answers, questions));
	const answered = $derived(questions.length - unanswered);
	const remaining = $derived(deadline === null ? 0 : secondsLeft(deadline, clock.now));
	const phase = $derived(assessment ? startState(assessment, clock.now, list.dataUpdatedAt) : null);

	onDestroy(() => clearTimeout(timer));

	/** Arms the deadline of a session: at zero the answers so far are submitted. */
	function arm(s: AssessmentSession, at: number) {
		clearTimeout(timer);
		timer = setTimeout(
			() => {
				if (session?.session_id !== s.session_id || submit.isPending) return;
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
		error = null;
		retry = null;
		result = null;
		try {
			const s = await start.mutateAsync(assessmentId);
			const at = localDeadline(s.remaining_seconds, s.time_limit_minutes, Date.now());
			answers = loadAnswers(s.session_id, s.questions);
			timeUp = false;
			session = s;
			deadline = at;
			arm(s, at);
		} catch (err) {
			error = assessmentErrorMessage(err);
			retry = isStartRefused(err) ? null : 'start';
		}
	}

	async function send() {
		const s = session;
		if (!s) return;
		confirmOpen = false;
		error = null;
		retry = null;
		try {
			const body = submitBody(s.session_id, answers, s.questions);
			result = await submit.mutateAsync({
				assessmentId,
				sessionId: body.session_id,
				answers: body.answers
			});
			close(s);
		} catch (err) {
			error = assessmentErrorMessage(err);
			if (isSessionGone(err)) {
				close(s);
				timeUp = false;
			} else {
				retry = 'submit';
			}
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

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<a
		href={resolve(localized('/seeker/assessments'))}
		class="flex items-center gap-1 text-sm text-muted-foreground hover:underline"
	>
		<ArrowLeftIcon class="size-4" aria-hidden="true" />
		{m.assess_back()}
	</a>

	{#if list.isPending}
		<Loading rows={4} />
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
	{:else}
		<h1 class="text-3xl font-extrabold tracking-tight break-words">
			{assessmentTitle(assessment.title)}
		</h1>

		{#if error}
			<div
				role="alert"
				class="flex flex-col gap-2 rounded-xl border border-destructive/30 bg-destructive/5 p-4 sm:flex-row sm:items-center sm:justify-between"
				data-testid="assess-error"
			>
				<p class="text-sm">{error}</p>
				{#if retry}
					<Button
						variant="outline"
						size="sm"
						class="min-h-11 sm:min-h-8"
						disabled={start.isPending || submit.isPending}
						onclick={again}
						data-testid="assess-error-retry"
					>
						{m.assess_try_again()}
					</Button>
				{/if}
			</div>
		{/if}

		{#if result}
			<AssessmentResultView {result} onRetry={() => void begin()} />
		{:else if session}
			{#if timeUp}
				<p class="text-sm font-medium" role="status">{m.assess_time_up()}</p>
			{/if}
			<div
				class="sticky top-16 z-10 flex flex-col gap-2 rounded-xl border bg-background p-3 shadow-sm"
			>
				<div class="flex items-center justify-between gap-2">
					<span class="text-sm text-muted-foreground" data-testid="assess-progress"
						>{m.assess_progress({ answered, total: questions.length })}</span
					>
					<span
						class={[
							'flex items-center gap-1 font-mono text-lg font-semibold tabular-nums',
							remaining <= 60 && 'text-destructive'
						]}
						aria-label={`${m.assess_time_left()} ${formatCountdown(remaining)}`}
						data-testid="assess-timer"
					>
						<TimerIcon class="size-4" aria-hidden="true" />{formatCountdown(remaining)}
					</span>
				</div>
				<Progress
					value={answered}
					max={questions.length || 1}
					aria-label={m.assess_progress({ answered, total: questions.length })}
				/>
			</div>

			<ol class="flex flex-col gap-4">
				{#each questions as q, i (q.id)}
					<li class="rounded-xl border p-4" data-testid="assess-question" data-question-id={q.id}>
						<fieldset class="flex flex-col gap-3" disabled={submit.isPending}>
							<legend class="mb-3 flex flex-col gap-1">
								<span class="text-xs text-muted-foreground"
									>{m.assess_question_n({ n: i + 1, total: questions.length })}</span
								>
								<span class="font-medium break-words whitespace-pre-line">{q.question}</span>
							</legend>
							<RadioGroup.Root
								value={answers[q.id] === undefined ? '' : String(answers[q.id])}
								onValueChange={(v) => choose(q.id, v)}
								disabled={submit.isPending}
							>
								{#each q.options as option, j (j)}
									<div class="flex items-start gap-3 rounded-lg px-1 py-1.5">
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

			<Button
				class="min-h-11 self-stretch sm:self-end"
				disabled={submit.isPending}
				onclick={askSubmit}
				data-testid="assess-submit"
			>
				{submit.isPending ? m.assess_submitting() : m.assess_submit()}
			</Button>
		{:else}
			<div class="flex flex-col gap-3 rounded-xl border p-6" data-testid="assess-intro">
				<p class="text-sm text-muted-foreground" data-testid="assess-attempts">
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
					<p class="text-sm text-muted-foreground">{m.assess_intro_pass()}</p>
				{/if}
				<Button
					class="min-h-11 self-start sm:min-h-9"
					disabled={start.isPending || phase === 'passed' || phase === 'exhausted'}
					onclick={() => void begin()}
					data-testid="assess-start"
				>
					{#if start.isPending}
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
			<Button
				disabled={submit.isPending}
				onclick={() => void send()}
				data-testid="assess-confirm-submit"
			>
				{m.assess_confirm_submit()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
