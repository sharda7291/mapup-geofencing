
import {
  Layout,
  Menu,
  Card,
  Row,
  Col,
  Table,
  Tag,
  Typography,
} from "antd";

import {
  DashboardOutlined,
  EnvironmentOutlined,
  CarOutlined,
  BellOutlined,
  HistoryOutlined,
} from "@ant-design/icons";

import { useEffect, useState } from "react";
import "./App.css";
import MapView from "./components/MapView";
import { Form, Input, Button, message, Select, Checkbox } from "antd";

import {
  getGeofences,
  getVehicles,
  getAlerts,
  getViolationHistory,
} from "./api";

const { Header, Sider, Content } = Layout;
const { Title, Text } = Typography;

function App() {
  const [geofences, setGeofences] = useState([]);
  const [vehicles, setVehicles] = useState([]);
  const [alerts, setAlerts] = useState([]);
  const [violations, setViolations] = useState([]);
  const [filters, setFilters] = useState({
  vehicle_id: "",
  geofence_id: "",
  event: "",
});
  const [liveStatus, setLiveStatus] = useState("Connecting...");

  useEffect(() => {
  const socket = new WebSocket("wss://mapup-geofencing-backend-fphg.onrender.com/ws/alerts");

  socket.onopen = () => {
    console.log("WebSocket connected");
    setLiveStatus("Connected");
  };

socket.onmessage = async (event) => {
  const newAlert = JSON.parse(event.data);

  setAlerts((previousAlerts) => [newAlert, ...previousAlerts]);

  try {
    const data = await getViolationHistory();
    setViolations(data.violations || []);
  } catch (error) {
    console.error("Violation refresh error:", error);
  }
};
  socket.onerror = (error) => {
    console.error("WebSocket error:", error);
    setLiveStatus("Connection error");
  };

  socket.onclose = () => {
    setLiveStatus("Disconnected");
  };

  return () => {
    socket.close();
  };
}, []);

  useEffect(() => {
    async function loadDashboard() {
      try {
        const [
          geoData,
          vehicleData,
          alertData,
          violationData,
        ] = await Promise.all([
          getGeofences(),
          getVehicles(),
          getAlerts(),
          getViolationHistory(),
        ]);

        setGeofences(geoData.geofences || []);
        setVehicles(vehicleData.vehicles || []);
        setAlerts((previousAlerts) => {
  const existing = alertData.alerts || [];
  const liveIds = new Set(previousAlerts.map((alert) => alert.id));

  return [
    ...previousAlerts,
    ...existing.filter((alert) => !liveIds.has(alert.id)),
  ];
});
        setViolations(violationData.violations || []);

      } catch (error) {
        console.error("Dashboard loading error:", error);
      }
    }

    loadDashboard();
  }, []);

  const alertColumns = [
    { title: "Vehicle ID", dataIndex: "vehicle_id" },
    { title: "Geofence ID", dataIndex: "geofence_id" },
    { title: "Event", dataIndex: "event" },
    { title: "Message", dataIndex: "message" },
    { title: "Time (ns)", dataIndex: "time_ns" },
  ];

  const violationColumns = [
    { title: "Violation ID", dataIndex: "id" },
    { title: "Vehicle ID", dataIndex: "vehicle_id" },
    { title: "Geofence ID", dataIndex: "geofence_id" },
    {
      title: "Event",
      dataIndex: "event",
      render: (event) => (
        <Tag color={event === "ENTER" ? "red" : "blue"}>
          {event}
        </Tag>
      ),
    },
    { title: "Time (ns)", dataIndex: "time_ns" },
  ];

  const registerVehicle = async (values) => {
  try {
    const response = await fetch("https://mapup-geofencing-backend-fphg.onrender.com/vehicles", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(values),
    });

    if (!response.ok) {
      throw new Error("Vehicle registration failed");
    }

    message.success("Vehicle registered successfully!");

    const data = await getVehicles();
    setVehicles(data.vehicles || []);
  } catch (error) {
    message.error(error.message);
  }
};
const updateVehicleLocation = async (values) => {
  try {
    const response = await fetch("https://mapup-geofencing-backend-fphg.onrender.com/vehicles/location", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        vehicle_id: values.vehicle_id,
        latitude: Number(values.latitude),
        longitude: Number(values.longitude),
      }),
    });

    if (!response.ok) {
      throw new Error("Location update failed");
    }

    message.success("Vehicle location updated!");
  } catch (error) {
    message.error(error.message);
  }
};

const createGeofence = async (values) => {
  try {
    const coordinates = [
      [Number(values.latitude1), Number(values.longitude1)],
      [Number(values.latitude2), Number(values.longitude2)],
      [Number(values.latitude3), Number(values.longitude3)],
      [Number(values.latitude4), Number(values.longitude4)],
      [Number(values.latitude1), Number(values.longitude1)],
    ];

    const response = await fetch("https://mapup-geofencing-backend-fphg.onrender.com/geofences", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        id: values.id,
        name: values.name,
        category: values.category,
        coordinates,
      }),
    });

    if (!response.ok) {
      throw new Error("Geofence creation failed");
    }

    message.success("Geofence created successfully!");

    const data = await getGeofences();
    setGeofences(data.geofences || []);
  } catch (error) {
    message.error(error.message);
  }
};

const configureAlert = async (values) => {
  try {
    const response = await fetch("https://mapup-geofencing-backend-fphg.onrender.com/alerts/configure", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        category: values.category,
        event: values.event,
        enabled: values.enabled,
      }),
    });

    if (!response.ok) {
      throw new Error("Alert configuration failed");
    }

    message.success("Alert configuration saved successfully!");
  } catch (error) {
    message.error(error.message);
  }
};

const filterViolations = async () => {
  try {
    const params = new URLSearchParams();

    if (filters.vehicle_id) {
      params.append("vehicle_id", filters.vehicle_id);
    }

    if (filters.geofence_id) {
      params.append("geofence_id", filters.geofence_id);
    }

    if (filters.event) {
      params.append("event", filters.event);
    }

    const response = await fetch(
      `https://mapup-geofencing-backend-fphg.onrender.com/violations/history?${params.toString()}`
    );

    if (!response.ok) {
      throw new Error("Failed to filter violations");
    }

    const data = await response.json();
    setViolations(data.violations || []);
  } catch (error) {
    message.error(error.message);
  }
};
  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Sider theme="dark" width={230}>
        <div className="logo">MAPUP</div>

        <Menu
          theme="dark"
          mode="inline"
          defaultSelectedKeys={["dashboard"]}
          items={[
            {
              key: "dashboard",
              icon: <DashboardOutlined />,
              label: "Dashboard",
            },
            {
              key: "geofences",
              icon: <EnvironmentOutlined />,
              label: "Geofences",
            },
            {
              key: "vehicles",
              icon: <CarOutlined />,
              label: "Vehicles",
            },
            {
              key: "alerts",
              icon: <BellOutlined />,
              label: "Alerts",
            },
            {
              key: "history",
              icon: <HistoryOutlined />,
              label: "Violation History",
            },
          ]}
        />
      </Sider>

      <Layout>
        <Header className="top-header">
          <Title level={4} style={{ margin: 0 }}>
            Geofencing Management
          </Title>
         <Text type="secondary">
  MapUp Assessment | Live Alerts: {liveStatus}
</Text>
        </Header>

        <Content className="dashboard-content">
          <Title level={3}>Dashboard Overview</Title>

          <Row gutter={[16, 16]}>
            {[
              ["Total Geofences", geofences.length],
              ["Registered Vehicles", vehicles.length],
              ["Total Alerts", alerts.length],
              ["Violations", violations.length],
            ].map(([label, value]) => (
              <Col xs={24} sm={12} lg={6} key={label}>
                <Card>
                  <Text type="secondary">{label}</Text>
                  <Title level={2}>{value}</Title>
                </Card>
              </Col>
            ))}
          </Row>
          <Card title="Create New Geofence" className="section-card">
  <Form layout="vertical" onFinish={createGeofence}>
    <Row gutter={16}>
      <Col span={8}>
        <Form.Item name="id" label="Geofence ID" rules={[{ required: true }]}>
          <Input placeholder="zone_002" />
        </Form.Item>
      </Col>

      <Col span={8}>
        <Form.Item name="name" label="Geofence Name" rules={[{ required: true }]}>
          <Input placeholder="Customer Area" />
        </Form.Item>
      </Col>

      <Col span={8}>
        <Form.Item name="category" label="Category" rules={[{ required: true }]}>
          <Input placeholder="delivery_zone" />
        </Form.Item>
      </Col>
    </Row>

    <Typography.Title level={5}>Polygon Coordinates</Typography.Title>

    <Row gutter={16}>
      {[1, 2, 3, 4].map((point) => (
        <Col span={6} key={point}>
          <Card size="small" title={`Point ${point}`}>
            <Form.Item
              name={`latitude${point}`}
              rules={[{ required: true, message: "Enter latitude" }]}
            >
              <Input type="number" placeholder="Latitude" />
            </Form.Item>

            <Form.Item
              name={`longitude${point}`}
              rules={[{ required: true, message: "Enter longitude" }]}
            >
              <Input type="number" placeholder="Longitude" />
            </Form.Item>
          </Card>
        </Col>
      ))}
    </Row>

    <Button type="primary" htmlType="submit">
      Create Geofence
    </Button>
  </Form>
</Card>

<Card title="Configure Alerts" className="section-card">
  <Form layout="inline" onFinish={configureAlert}>
    <Form.Item
      name="category"
      rules={[{ required: true, message: "Select category" }]}
    >
      <Select
        placeholder="Select Category"
        style={{ width: 180 }}
        options={[
          { value: "delivery_zone", label: "Delivery Zone" },
          { value: "restricted_zone", label: "Restricted Zone" },
          { value: "toll_zone", label: "Toll Zone" },
          { value: "customer_area", label: "Customer Area" },
        ]}
      />
    </Form.Item>

    <Form.Item
      name="event"
      rules={[{ required: true, message: "Select event" }]}
    >
      <Select
        placeholder="Select Event"
        style={{ width: 140 }}
        options={[
          { value: "ENTER", label: "ENTER" },
          { value: "EXIT", label: "EXIT" },
        ]}
      />
    </Form.Item>

    <Form.Item
      name="enabled"
      valuePropName="checked"
      initialValue={true}
    >
      <Checkbox>Enabled</Checkbox>
    </Form.Item>

    <Form.Item>
      <Button type="primary" htmlType="submit">
        Save Configuration
      </Button>
    </Form.Item>
  </Form>
</Card>

                    <Card title="Register New Vehicle" className="section-card">
            <Form layout="inline" onFinish={registerVehicle}>
              <Form.Item
                name="id"
                rules={[{ required: true, message: "Enter vehicle ID" }]}
              >
                <Input placeholder="Vehicle ID" />
              </Form.Item>

              <Form.Item
                name="name"
                rules={[{ required: true, message: "Enter vehicle name" }]}
              >
                <Input placeholder="Vehicle Name" />
              </Form.Item>

              <Form.Item
                name="type"
                rules={[{ required: true, message: "Enter vehicle type" }]}
              >
                <Input placeholder="Vehicle Type" />
              </Form.Item>

              <Form.Item>
                <Button type="primary" htmlType="submit">
                  Register Vehicle
                </Button>
              </Form.Item>
            </Form>
          </Card>
          <Card title="Update Vehicle Location" className="section-card">
  <Form layout="inline" onFinish={updateVehicleLocation}>
    <Form.Item
      name="vehicle_id"
      rules={[{ required: true, message: "Enter vehicle ID" }]}
    >
      <Input placeholder="Vehicle ID (e.g. veh_001)" />
    </Form.Item>

    <Form.Item
      name="latitude"
      rules={[{ required: true, message: "Enter latitude" }]}
    >
      <Input type="number" placeholder="Latitude" />
    </Form.Item>

    <Form.Item
      name="longitude"
      rules={[{ required: true, message: "Enter longitude" }]}
    >
      <Input type="number" placeholder="Longitude" />
    </Form.Item>

    <Form.Item>
      <Button type="primary" htmlType="submit">
        Update Location
      </Button>
    </Form.Item>
  </Form>
</Card>

          <Card title="Geofence Map" className="section-card">
            <MapView />
          </Card>

          <Card title="Recent Alerts" className="section-card">
            <Table
              rowKey="id"
              pagination={false}
              dataSource={alerts}
              columns={alertColumns}
              locale={{ emptyText: "No alerts available yet" }}
            />
          </Card>

<Card title="Filter Violations" className="section-card">
  <Form layout="inline" onFinish={filterViolations}>
    <Form.Item>
      <Input
        placeholder="Vehicle ID"
        value={filters.vehicle_id}
        onChange={(e) =>
          setFilters({ ...filters, vehicle_id: e.target.value })
        }
      />
    </Form.Item>

    <Form.Item>
      <Input
        placeholder="Geofence ID"
        value={filters.geofence_id}
        onChange={(e) =>
          setFilters({ ...filters, geofence_id: e.target.value })
        }
      />
    </Form.Item>

    <Form.Item>
      <Select
        placeholder="Select Event"
        allowClear
        style={{ width: 140 }}
        value={filters.event || undefined}
        onChange={(value) =>
          setFilters({ ...filters, event: value || "" })
        }
        options={[
          { value: "ENTER", label: "ENTER" },
          { value: "EXIT", label: "EXIT" },
        ]}
      />
    </Form.Item>

    <Form.Item>
      <Button type="primary" htmlType="submit">
        Apply Filters
      </Button>
    </Form.Item>
  </Form>
</Card>
          <Card title="Violation History" className="section-card">
            <Table
              rowKey="id"
              pagination={{ pageSize: 5 }}
              dataSource={violations}
              columns={violationColumns}
              locale={{ emptyText: "No violations available yet" }}
            />
          </Card>
        </Content>
      </Layout>
    </Layout>
  );
}

export default App;
