interface Props {
  provedor?: string;
}

export function ProviderBadge({ provedor }: Props) {
  if (!provedor) return null;
  return (
    <span className="inline-flex items-center rounded-full bg-cutia-100 px-2 py-0.5 text-xs font-medium text-cutia-800 dark:bg-cutia-900 dark:text-cutia-200">
      {provedor}
    </span>
  );
}
