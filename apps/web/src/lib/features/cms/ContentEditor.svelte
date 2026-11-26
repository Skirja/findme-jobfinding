<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { fromAction } from 'svelte/attachments';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { contentDeleteError, s18SubmitError } from '#lib/features/admin/errors.js';
	import {
		contentStatusLabel,
		contentStatusVariant,
		contentTypeLabel
	} from '#lib/features/admin/labels.js';
	import { CONTENT_TYPES } from '#lib/features/admin/params.js';
	import { createContentDelete, createContentSave } from '#lib/features/admin/queries.js';
	import {
		charCount,
		CONTENT_BODY_MAX,
		contentBody,
		contentForm,
		contentHasCategory,
		contentSchema,
		SEO_DESCRIPTION_MAX,
		SEO_TITLE_MAX
	} from '#lib/features/admin/schemas.js';
	import type { AdminContent, ContentStatus } from '#lib/features/admin/types.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { blogCategoryLabel } from '#lib/features/blog/labels.js';
	import { BLOG_CATEGORIES } from '#lib/features/blog/params.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { backHref } from '#lib/url-state.svelte.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { unsavedGuard } from '#lib/unsaved.svelte.js';
	import { editKey, saveOutcome, type SaveOutcome } from './editor';
	import MarkdownPreview from './MarkdownPreview.svelte';
	import ParentPicker from './ParentPicker.svelte';
	import SaveActions from './SaveActions.svelte';

	/**
	 * The CMS editor (FR-720): slug, title, type, parent (picked by title), the markdown body
	 * with a live preview tab, and SEO metadata. The status has no field of its own: the save
	 * bar saves the input into a status ("Simpan draf", "Simpan & terbitkan", or a status from
	 * its menu), so publishing always publishes what is on screen (H-10, campus-admin-12).
	 * Unsaved input asks before leaving the page. A saved item can be deleted (soft delete)
	 * after a confirmation that starts on "Batal" (T4).
	 */
	let { content }: { content: AdminContent | null } = $props();

	const save = createContentSave();
	const remove = createContentDelete();
	const locale = $derived(getLocale());
	let formError = $state<string | null>(null);
	let tab = $state('write');
	/** The status the pressed save action gives the item. */
	let target: ContentStatus = 'draft';
	/** Set once the item is deleted: the page then leaves without asking. */
	let gone = false;

	// The page mounts one editor per item, so the form starts from the item once.
	const form = superForm(
		defaults(
			untrack(() => contentForm(content)),
			zod4(contentSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(contentSchema),
			async onUpdate({ form: f }) {
				formError = null;
				const status = target;
				if (!f.valid) {
					tab = 'write';
					return;
				}
				const before = content?.status ?? null;
				try {
					const body = contentBody({ ...f.data, status });
					if (content) {
						const next = await save.mutateAsync({ kind: 'update', id: content.id, body });
						f.data = contentForm(next);
						savedKey = editKey(f.data);
						toast.success(outcomeMessage(saveOutcome(before, next.status)));
					} else {
						const next = await save.mutateAsync({ kind: 'create', body });
						savedKey = editKey(f.data);
						toast.success(outcomeMessage(saveOutcome(null, next.status)));
						await goto(resolve(localized(`/admin/cms/${next.id}`)), { replace: true });
					}
				} catch (err) {
					formError = s18SubmitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
	const bodyLength = $derived(charCount($formData.body));

	// The input as last saved: unsaved input is a difference from it (T3).
	let savedKey = $state(editKey(untrack(() => $formData)));
	const dirty = $derived(editKey($formData) !== savedKey);
	unsavedGuard(() => !gone && dirty, { message: m.admin_cms_unsaved() });

	function outcomeMessage(outcome: SaveOutcome): string {
		switch (outcome) {
			case 'created':
				return m.admin_cms_created();
			case 'published':
				return m.admin_cms_published();
			case 'archived':
				return m.admin_cms_archived();
			case 'unpublished':
				return m.admin_cms_unpublished();
			case 'saved':
				return m.admin_cms_saved();
		}
	}

	/** A status from the save bar's menu: the same save, submitted by the form. */
	function saveFromMenu(status: ContentStatus) {
		target = status;
		form.submit();
	}

	let deleting = $state(false);
	let deletePending = $state(false);
	let deleteError = $state<string | null>(null);
	let cancelButton = $state<HTMLButtonElement | null>(null);

	function askDelete() {
		deleteError = null;
		deleting = true;
	}

	async function destroy() {
		if (!content) return;
		deleteError = null;
		deletePending = true;
		try {
			await remove.mutateAsync(content.id);
			gone = true;
			deleting = false;
			toast.success(m.admin_cms_deleted({ title: content.title }));
			await goto(resolve(backHref('/admin/cms')));
		} catch (err) {
			deleteError = contentDeleteError(err);
		} finally {
			deletePending = false;
		}
		if (deleteError) {
			// Both buttons were disabled while it ran: bring focus back to "Batal", never the action.
			await tick();
			cancelButton?.focus();
		}
	}
</script>

<div class="flex flex-col gap-6">
	{#if content}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="flex flex-wrap items-center gap-2 text-body-md text-on-surface-variant">
				<Badge variant={contentStatusVariant(content.status)} data-testid="cms-current-status">
					{contentStatusLabel(content.status)}
				</Badge>
				<span>{contentTypeLabel(content.type)}</span>
				<span>· {m.admin_cms_updated({ date: formatDateTime(content.updated_at, locale) })}</span>
				{#if content.published_at}
					<span>
						· {m.admin_cms_published_at({ date: formatDateTime(content.published_at, locale) })}
					</span>
				{/if}
			</div>
			<Button
				variant="outline"
				class="self-start text-destructive sm:self-auto"
				onclick={askDelete}
				data-testid="cms-delete"
			>
				<TrashIcon aria-hidden="true" />
				{m.admin_cms_delete()}
			</Button>
		</div>
	{/if}

	<FormAlert message={formError} />
	<form method="POST" {@attach fromAction(enhance)} class="flex flex-col gap-4" novalidate>
		<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
			<Form.Field {form} name="title">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_cms_field_title()}</Form.Label>
						<Input {...props} bind:value={$formData.title} data-testid="cms-title" />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="slug">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_slug()}</Form.Label>
						<Input {...props} bind:value={$formData.slug} data-testid="cms-slug" />
					{/snippet}
				</Form.Control>
				<Form.Description>{m.admin_slug_hint()}</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="type">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_content_type()}</Form.Label>
						<select
							{...props}
							class={selectClass}
							bind:value={$formData.type}
							data-testid="cms-field-type"
						>
							{#each CONTENT_TYPES as t (t)}
								<option value={t}>{contentTypeLabel(t)}</option>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			{#if contentHasCategory($formData.type)}
				<Form.Field {form} name="category">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_cms_category()}</Form.Label>
							<select
								{...props}
								class={selectClass}
								bind:value={$formData.category}
								data-testid="cms-field-category"
							>
								<option value="">{m.admin_cms_category_none()}</option>
								{#each BLOG_CATEGORIES as c (c)}
									<option value={c}>{blogCategoryLabel(c)}</option>
								{/each}
							</select>
						{/snippet}
					</Form.Control>
					<Form.Description>{m.admin_cms_category_hint()}</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
			{/if}
			<Form.Field {form} name="parent_id" class="md:col-span-2">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_cms_parent()}</Form.Label>
						<ParentPicker
							bind:value={$formData.parent_id}
							selfId={content?.id ?? null}
							control={props}
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>{m.admin_cms_parent_hint()}</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
		</div>

		<Form.Field {form} name="body">
			<Tabs.Root bind:value={tab}>
				<Tabs.List>
					<Tabs.Trigger value="write" data-testid="cms-tab-write"
						>{m.admin_cms_write()}</Tabs.Trigger
					>
					<Tabs.Trigger value="preview" data-testid="cms-tab-preview">
						{m.admin_cms_preview()}
					</Tabs.Trigger>
				</Tabs.List>
				<Tabs.Content value="write" class="flex flex-col gap-2">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_cms_body()}</Form.Label>
							<Textarea
								{...props}
								rows={16}
								class="font-mono text-body-md"
								bind:value={$formData.body}
								data-testid="cms-body"
							/>
						{/snippet}
					</Form.Control>
					<Form.Description>
						{m.admin_cms_body_hint()} · {m.admin_field_count({
							count: bodyLength,
							max: CONTENT_BODY_MAX
						})}
					</Form.Description>
				</Tabs.Content>
				<Tabs.Content value="preview" class="rounded-shape-md border border-outline-variant p-4">
					{#if $formData.body.trim() === ''}
						<p class="text-body-md text-on-surface-variant">{m.admin_cms_preview_empty()}</p>
					{:else}
						<MarkdownPreview source={$formData.body} />
					{/if}
				</Tabs.Content>
			</Tabs.Root>
			<Form.FieldErrors />
		</Form.Field>

		<fieldset class="flex flex-col gap-4 rounded-shape-md border border-outline-variant p-4">
			<legend class="px-1 text-title-sm">{m.admin_cms_seo()}</legend>
			<Form.Field {form} name="seo_title">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_cms_seo_title()}</Form.Label>
						<Input {...props} bind:value={$formData.seo_title} data-testid="cms-seo-title" />
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({
						count: charCount($formData.seo_title.trim()),
						max: SEO_TITLE_MAX
					})}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="seo_description">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_cms_seo_description()}</Form.Label>
						<Textarea
							{...props}
							rows={3}
							bind:value={$formData.seo_description}
							data-testid="cms-seo-description"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({
						count: charCount($formData.seo_description.trim()),
						max: SEO_DESCRIPTION_MAX
					})}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="og_image">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_cms_og_image()}</Form.Label>
						<Input
							{...props}
							type="url"
							inputmode="url"
							placeholder="https://"
							bind:value={$formData.og_image}
							data-testid="cms-og-image"
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		</fieldset>

		<SaveActions
			current={content?.status ?? null}
			submitting={$submitting}
			onIntent={(status) => (target = status)}
			onMenu={saveFromMenu}
		/>
	</form>
</div>

<Dialog.Root bind:open={deleting}>
	<Dialog.Content
		showCloseButton={false}
		class="rounded-shape-xl"
		interactOutsideBehavior={deletePending ? 'ignore' : 'close'}
		escapeKeydownBehavior={deletePending ? 'ignore' : 'close'}
		onOpenAutoFocus={(e) => {
			// Never start on the action: a stray Enter must not delete.
			e.preventDefault();
			cancelButton?.focus();
		}}
		data-testid="cms-delete-dialog"
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">
				{m.admin_cms_delete_title({ title: content?.title ?? '' })}
			</Dialog.Title>
			<Dialog.Description class="text-body-md text-on-surface-variant">
				{m.admin_cms_delete_body()}
			</Dialog.Description>
		</Dialog.Header>
		{#if deleteError}
			<p
				role="alert"
				class="rounded-shape-sm bg-error-container px-3 py-2 text-body-md text-on-error-container"
			>
				{deleteError}
			</p>
		{/if}
		<Dialog.Footer>
			<Button
				variant="outline"
				bind:ref={cancelButton}
				disabled={deletePending}
				onclick={() => (deleting = false)}
			>
				{m.admin_cancel()}
			</Button>
			<Button
				variant="destructive"
				data-variant="destructive"
				disabled={deletePending}
				onclick={destroy}
				data-testid="cms-delete-confirm"
			>
				{deletePending ? m.common_deleting() : m.admin_cms_delete()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
