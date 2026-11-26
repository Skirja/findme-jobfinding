/**
 * What the add/edit dialog of a profile entry (EntryList) hands its form: `done` closes it after
 * a save, `cancel` asks to close it (with "Buang perubahan?" when there is a draft), and `track`
 * registers how the form tells whether its input differs from what was saved (T3, seeker-23).
 */
export interface EntryFormControls {
	done: () => void;
	cancel: () => void;
	track: (isDirty: () => boolean) => void;
}
