import AppLayout from "@/layouts/AppLayout";
import { ChartAreaInteractive } from "@/components/chart-area-interactive";
import { DataTable } from "@/components/data-table";
import { SectionCards } from "@/components/section-cards";

import data from "../app/dashboard/data.json";

function Devices() {
  return (
    <>
      <div className="w-full">
        <DataTable data={data} />
      </div>
    </>
  );
}

Devices.layout = (page) => <AppLayout title="Devices">{page}</AppLayout>;

export default Devices;
