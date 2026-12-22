import { describe, expect, it } from 'vitest';
import { leerDatosNotificacion } from './destinoNotificacion';

describe('leerDatosNotificacion', () => {
  it('lee una alerta de zona', () => {
    expect(leerDatosNotificacion({ tipo: 'zona', reporteId: 'r1', titulo: 'Inundación', lat: 32.5, lng: -117 })).toEqual({
      tipo: 'zona',
      reporteId: 'r1',
      titulo: 'Inundación',
      lat: 32.5,
      lng: -117,
    });
  });

  it('lee un cambio de estado de un reporte propio', () => {
    expect(leerDatosNotificacion({ tipo: 'mi_reporte', reporteId: 'r2' })).toEqual({ tipo: 'mi_reporte', reporteId: 'r2' });
  });

  it('pone un título por defecto si la zona no lo trae', () => {
    expect(leerDatosNotificacion({ tipo: 'zona', reporteId: 'r1', lat: 1, lng: 2 })?.tipo).toBe('zona');
  });

  it('ignora datos ajenos o incompletos', () => {
    expect(leerDatosNotificacion(undefined)).toBeNull();
    expect(leerDatosNotificacion({})).toBeNull();
    expect(leerDatosNotificacion({ tipo: 'zona', reporteId: 'r1' })).toBeNull();
    expect(leerDatosNotificacion({ tipo: 'otro', reporteId: 'r1' })).toBeNull();
    expect(leerDatosNotificacion({ tipo: 'mi_reporte', reporteId: '' })).toBeNull();
  });
});
