export function FormError({ message }: { message?: string }) {
  return message ? (
    <p role="alert" className="text-caption text-danger-ink">
      {message}
    </p>
  ) : null;
}
