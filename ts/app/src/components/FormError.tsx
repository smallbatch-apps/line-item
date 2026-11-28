export function FormError({ message }: { message?: string }) {
  return message ? <p className="text-sm text-red-700 dark:text-red-400">{message}</p> : null;
}
