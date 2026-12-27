import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { setupOffline } from './offline';

setupOffline();

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#1B1A16',
    },
});
