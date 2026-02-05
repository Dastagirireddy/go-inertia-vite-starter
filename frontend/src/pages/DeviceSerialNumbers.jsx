import AppLayout from "@/layouts/AppLayout";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Badge } from "@/components/ui/badge";
import { useEffect, useState } from "react";

const mockData = [
  {
    id: 1,
    serial: "SN-001-2024",
    device: "Temperature Sensor A",
    status: "Active",
  },
  {
    id: 2,
    serial: "SN-002-2024",
    device: "Pressure Sensor B",
    status: "Inactive",
  },
  {
    id: 3,
    serial: "SN-003-2024",
    device: "Humidity Sensor C",
    status: "Active",
  },
  {
    id: 4,
    serial: "SN-004-2024",
    device: "Vibration Sensor D",
    status: "Maintenance",
  },
  {
    id: 5,
    serial: "SN-005-2024",
    device: "Flow Sensor E",
    status: "Active",
  },
];

function DeviceSerialNumbers() {
  const [data, setData] = useState([]);

  useEffect(() => {
    // Simulate an API query; replace with real data fetching if needed
    setData(mockData);
  }, []);

  return (
    <div className="p-6">
      <h2 className="mb-4 text-2xl font-semibold text-center">
        Device Serial Numbers
      </h2>
      <Table className="divide-y divide-gray-50">
        <TableHeader className="border-b border-gray-50 bg-gray-100">
          <TableRow>
            <TableHead className="text-left">Serial</TableHead>
            <TableHead className="text-left">Device</TableHead>
            <TableHead className="text-left">Status</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {data.map((item) => (
            <TableRow
              key={item.id}
              className="border-b border-gray-200 hover:bg-gray-50 data-[state=selected]:bg-gray-200"
            >
              <TableCell>{item.serial}</TableCell>
              <TableCell>{item.device}</TableCell>
              <TableCell>
                <Badge
                  variant={
                    item.status === "Active"
                      ? "secondary"
                      : item.status === "Inactive"
                        ? "destructive"
                        : "outline"
                  }
                >
                  {item.status}
                </Badge>
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}

DeviceSerialNumbers.layout = (page) => (
  <AppLayout title="Device Serial Numbers">{page}</AppLayout>
);

export default DeviceSerialNumbers;
