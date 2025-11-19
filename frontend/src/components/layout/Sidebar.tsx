import React from 'react';
import { LayoutDashboard, FolderGit2, Settings, BookOpen } from 'lucide-react';
import styles from './Sidebar.module.css';
import Link from 'next/link';

const navItems = [
    { icon: LayoutDashboard, label: 'Dashboard', href: '/' },
    { icon: FolderGit2, label: 'My Apps', href: '/apps' },
    { icon: BookOpen, label: 'Documentation', href: '/docs' },
    { icon: Settings, label: 'Settings', href: '/settings' },
];

export const Sidebar: React.FC = () => {
    return (
        <aside className={styles.sidebar}>
            <nav className={styles.nav}>
                {navItems.map((item) => (
                    <Link key={item.href} href={item.href} className={styles.navItem}>
                        <item.icon size={20} />
                        <span>{item.label}</span>
                    </Link>
                ))}
            </nav>
        </aside>
    );
};
