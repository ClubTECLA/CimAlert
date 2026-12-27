import { env } from '@/lib/env';
import { dependenciasHttp } from './http';
import { dependenciasMock } from './mock';
import type { DependenciasApi } from './port';

export const dependenciasApi: DependenciasApi = env.useMocks ? dependenciasMock : dependenciasHttp;
