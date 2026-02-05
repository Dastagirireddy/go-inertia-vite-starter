   import AppLayout from "@/layouts/AppLayout";
   import { ChartAreaInteractive } from "@/components/chart-area-interactive";
   import { DataTable } from "@/components/data-table";
   import { SectionCards } from "@/components/section-cards";
   import data from "../app/dashboard/data.json";

   function Home() {
     return (
       <div className="grid grid-cols-1 gap-6 md:grid-cols-12">
         <div className="md:col-span-12">
           <SectionCards />
         </div>

         <div className="md:col-span-12">
           <div className="w-full overflow-hidden rounded-xl shadow-sm border">
             <ChartAreaInteractive />
           </div>
         </div>

         <div className="md:col-span-12">
           <div className="w-full rounded-xl shadow-sm border p-4">
             <DataTable data={data} />
           </div>
         </div>
       </div>
     );
   }

   Home.layout = (page) => <AppLayout>{page}</AppLayout>;

   export default Home;