import { Header } from "@/components/layout/Header";
import { Sidebar } from "@/components/layout/Sidebar";
import styles from "@/components/layout/layout.module.css";
import { Button } from "@/components/ui/Button";

export default function Home() {
  return (
    <div className={styles.container}>
      <Header />
      <Sidebar />
      <main className={styles.main}>
        <div className="flex justify-between items-center mb-8">
          <div>
            <h1 className="text-2xl font-bold">Dashboard</h1>
            <p className="text-muted">Welcome back to your AI Portal.</p>
          </div>
          <Button>+ New Application</Button>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {/* Placeholder for App Cards */}
          <div className="p-6 rounded-lg border bg-card text-card-foreground shadow-sm" style={{ backgroundColor: 'var(--surface)', border: '1px solid var(--border)' }}>
            <h3 className="font-bold mb-2">My First App</h3>
            <p className="text-sm text-muted mb-4">Created 2 days ago</p>
            <Button variant="outline" size="sm">Manage</Button>
          </div>
        </div>
      </main>
    </div>
  );
}
