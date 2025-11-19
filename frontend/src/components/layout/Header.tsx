import React from 'react';
import { Bell, User } from 'lucide-react';
import styles from './Header.module.css';
import { Button } from '../ui/Button';

export const Header: React.FC = () => {
    return (
        <header className={styles.header}>
            <div className={styles.logo}>
                <div className={styles.logoIcon} />
                <span className={styles.logoText}>AI Portal</span>
            </div>

            <div className={styles.actions}>
                <Button variant="ghost" size="sm">
                    <Bell size={20} />
                </Button>
                <div className={styles.userProfile}>
                    <div className={styles.avatar}>
                        <User size={20} />
                    </div>
                    <span className={styles.username}>Admin User</span>
                </div>
            </div>
        </header>
    );
};
