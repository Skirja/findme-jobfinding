import { toast } from 'svelte-sonner';
import { profileErrorMessage } from './errors';

/** Runs a profile action and reports it: a success toast when done is given, an error toast on failure. */
export async function toastAction(action: () => Promise<unknown>, done?: string): Promise<void> {
	try {
		await action();
		if (done) toast.success(done);
	} catch (err) {
		toast.error(profileErrorMessage(err));
	}
}
