import { describe, expect, it } from 'vitest';
import { comentariosVisibles, fotoPropia } from './soloLoMio';

const foto = (user_id: string) => ({ url: `http://x/${user_id}.jpg`, user_id });
const comentario = (id: number, user_id: string, es_oficial = false) => ({
  id, reporte_id: 'r1', user_id, autor: 'x', es_oficial, comentario: 'hola', created_at: '',
});

describe('fotoPropia', () => {
  it('devuelve solo la foto del usuario', () => {
    expect(fotoPropia([foto('a'), foto('b')], 'b')).toEqual(foto('b'));
  });
  it('un invitado o quien no subió nada no ve ninguna', () => {
    expect(fotoPropia([foto('a')], undefined)).toBeUndefined();
    expect(fotoPropia([foto('a')], 'b')).toBeUndefined();
    expect(fotoPropia(undefined, 'a')).toBeUndefined();
  });
});

describe('comentariosVisibles', () => {
  const lista = [comentario(1, 'a'), comentario(2, 'b'), comentario(3, 'o', true)];
  it('muestra los propios y los oficiales', () => {
    expect(comentariosVisibles(lista, 'a').map((c) => c.id)).toEqual([1, 3]);
  });
  it('un invitado solo ve los oficiales', () => {
    expect(comentariosVisibles(lista, undefined).map((c) => c.id)).toEqual([3]);
  });
});