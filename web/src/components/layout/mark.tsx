export function Mark() {
  return (
    <span
      aria-hidden
      className="relative mr-1.5 font-heading text-2xl leading-none font-bold"
    >
      R
      <span className="absolute -top-0.5 -right-2 size-[7px] rounded-full bg-primary" />
    </span>
  );
}
