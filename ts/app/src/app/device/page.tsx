import { redirect } from "next/navigation";
import { currentSession } from "@/lib/api";
import { DeviceApproveForm } from "@/components/DeviceApproveForm";

export default async function Device(props: PageProps<"/device">) {
  const { code } = await props.searchParams;
  const value = typeof code === "string" ? code : "";
  if (!(await currentSession())) {
    redirect(`/login?next=${encodeURIComponent(`/device?code=${value}`)}`);
  }
  return (
    <div className="mx-auto flex max-w-sm flex-col gap-6 pt-10">
      <div>
        <h1 className="text-2xl font-semibold">Sign in the CLI</h1>
        <p className="mt-1 text-sm text-zinc-500">
          Approving gives <code className="font-mono">line-item</code> on that machine a token for each of your orgs.
        </p>
      </div>
      <DeviceApproveForm code={value} />
    </div>
  );
}
