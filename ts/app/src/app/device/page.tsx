import { redirect } from "next/navigation";
import { currentSession } from "@/lib/api";
import { CenteredCard } from "@/components/CenteredCard";
import { DeviceApproveForm } from "@/components/DeviceApproveForm";

export default async function Device(props: PageProps<"/device">) {
  const { code } = await props.searchParams;
  const value = typeof code === "string" ? code : "";
  if (!(await currentSession())) {
    redirect(`/login?next=${encodeURIComponent(`/device?code=${value}`)}`);
  }
  return (
    <CenteredCard
      title="Approve CLI sign-in"
      description={
        <>
          Approving gives <span className="num">line-item</span> on that machine a token for each of your orgs. Check the code matches your terminal.
        </>
      }
    >
      <DeviceApproveForm code={value} />
    </CenteredCard>
  );
}
