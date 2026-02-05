import AppLayout from "@/layouts/AppLayout";
import { ChartAreaInteractive } from "@/components/chart-area-interactive";
import { DataTable } from "@/components/data-table";
import { SectionCards } from "@/components/section-cards";

import data from "../app/dashboard/data.json";

function DevicePaths() {
  return (
    <>
      <SectionCards />

      <div className="w-full overflow-hidden rounded-xl border">
        <ChartAreaInteractive />
      </div>

      <div className="w-full">
        <DataTable data={data} />
      </div>
    </>
  );
}

DevicePaths.layout = (page) => (
  <AppLayout title="Device Paths">{page}</AppLayout>
);

export default DevicePaths;
