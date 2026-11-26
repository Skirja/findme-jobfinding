<script lang="ts">
	import { untrack } from 'svelte';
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
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { blogCategoryLabel } from '#lib/features/blog/labels.js';
	import { BLOG_CATEGORIES } from '#lib/features/blog/params.js';
	import MarkdownPreview from '#lib/features/cms/MarkdownPreview.svelte';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { adminErrorMessage, contentDeleteError, s18SubmitError } from './errors';
	import { contentStatusLabel, contentStatusVariant, contentTypeLabel } from './labels';
	import { canPublish, CONTENT_STATUSES, CONTENT_TYPES } from './params';
	import { createContentDelete, createContentSave } from './queries';
	import {
		charCount,
		CONTENT_BODY_MAX,
		contentBody,
		contentForm,
		contentHasCategory,
		contentSchema,
		SEO_DESCRIPTION_MAX,
		SEO_TITLE_MAX
	} from './schemas';
	import type { AdminContent } from './types';

	/**
	 * The CMS editor (FR-720): slug, title, type, status, parent, the markdown body with a live
	 * preview tab, and SEO metadata. An existing item can be published and deleted (soft
	 * delete, after a confirmation).
	 */
	let { content }: { content: AdminContent | null } = $props();

	const save = createContentSave();
	const remove = createContentDelete();
	const locale = $derived(getLocale());
	let formError = $state<string | null>(null);
	let actionError = $state<string | null>(null);
	let confirmDelete = $state(false);
	let tab = $state('write');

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
				if (!f.valid) {
					tab = 'write';
					return;
				}
				try {
					const body = contentBody(f.data);
					if (content) {
						const saved = await save.mutateAsync({ kind: 'update', id: content.id, body });
						f.data = contentForm(saved);
						toast.success(m.admin_cms_saved());
					} else {
						const saved = await save.mutateAsync({ kind: 'create', body });
						toast.success(m.admin_cms_created());
						await goto(resolve(localized(`/admin/cms/${saved.id}`)), { replace: true });
					}
				} catch (err) {
					formError = s18SubmitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
	const bodyLength = $derived(charCount($formData.body));

	async function publish() {
		if (!content) return;
		actionError = null;
		try {
			const saved = await save.mutateAsync({ kind: 'publish', id: content.id });
			$formData.status = saved.status;
			toast.success(m.admin_cms_published());
		} catch (err) {
			actionError = adminErrorMessage(err);
		}
	}

	async function destroy() {
		if (!content) return;
		actionError = null;
		try {
			await remove.mutateAsync(content.id);
			confirmDelete = false;
			toast.success(m.admin_cms_deleted({ title: content.title }));
			await goto(resolve(localized('/admin/cms')));
		} catch (err) {
			confirmDelete = false;
			actionError = contentDeleteError(err);
		}
	}
</script>

<div class="flex flex-col gap-6">
	{#if content}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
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
			<div class="flex flex-wrap gap-2">
				<Button variant="outline" onclick={() => (confirmDelete = true)} data-testid="cms-delete">
					{m.admin_cms_delete()}
				</Button>
				{#if canPublish(content)}
					<Button disabled={save.isPending} onclick={publish} data-testid="cms-publish">
						{m.admin_cms_publish()}
					</Button>
				{/if}
			</div>
		</div>
		{#if canPublish(content)}
			<p class="text-xs text-muted-foreground">{m.admin_cms_publish_hint()}</p>
		{/if}
		<FormAlert message={actionError} />
	{/if}

	<FormAlert message={formError} />
	<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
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
			<Form.Field {form} name="status">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_content_status()}</Form.Label>
						<select
							{...props}
							class={selectClass}
							bind:value={$formData.status}
							data-testid="cms-field-status"
						>
							{#each CONTENT_STATUSES as s (s)}
								<option value={s}>{contentStatusLabel(s)}</option>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			{#if contentHasCategory($formData.type)}
				<Form.Field {form} name="category" class="md:col-span-2">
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
						<Input
							{...props}
							placeholder={m.admin_logs_id_placeholder()}
							bind:value={$formData.parent_id}
							data-testid="cms-parent"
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
								class="font-mono text-sm"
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
				<Tabs.Content value="preview" class="rounded-xl border p-4">
					{#if $formData.body.trim() === ''}
						<p class="text-sm text-muted-foreground">{m.admin_cms_preview_empty()}</p>
					{:else}
						<MarkdownPreview source={$formData.body} />
					{/if}
				</Tabs.Content>
			</Tabs.Root>
			<Form.FieldErrors />
		</Form.Field>

		<fieldset class="flex flex-col gap-4 rounded-xl border p-4">
			<legend class="px-1 text-sm font-medium">{m.admin_cms_seo()}</legend>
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

		<Form.Button disabled={$submitting} class="self-end" data-testid="cms-save">
			{$submitting ? m.admin_saving() : m.admin_save()}
		</Form.Button>
	</form>
</div>

<Dialog.Root bind:open={confirmDelete}>
	<Dialog.Content data-testid="cms-delete-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.admin_cms_delete_title({ title: content?.title ?? '' })}</Dialog.Title>
			<Dialog.Description>{m.admin_cms_delete_body()}</Dialog.Description>
		</Dialog.Header>
		<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
			<Button variant="outline" onclick={() => (confirmDelete = false)}>{m.admin_cancel()}</Button>
			<Button
				variant="destructive"
				disabled={remove.isPending}
				onclick={destroy}
				data-testid="cms-delete-confirm"
			>
				{remove.isPending ? m.admin_saving() : m.admin_cms_delete()}
			</Button>
		</div>
	</Dialog.Content>
</Dialog.Root>
