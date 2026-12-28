import { Image } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import { esIconoDelSistema } from './categorias';
import { urlImagenIcono } from './imagenIcono';
import { iconoSvg, pinturaDeIcono } from './iconosCategoria';

interface IconoCategoriaProps {
  /** Clave del icono (`iconoDeCategoria`). */
  icono: string;
  size: number;
  color?: string;
}

// Icono de categoría: los del sistema son los mismos de la web (`iconosCategoria.ts`), dibujados con react-native-svg;
// los que subió un administrador, su imagen teñida del color.
export function IconoCategoria({ icono, size, color = 'white' }: IconoCategoriaProps) {
  if (!esIconoDelSistema(icono)) {
    return (
      <Image
        source={{ uri: urlImagenIcono(icono) }}
        style={{ width: size, height: size, tintColor: color }}
        resizeMode="contain"
      />
    );
  }
  const trazos = iconoSvg(icono);
  const pintura = pinturaDeIcono(trazos, color);
  return (
    <Svg width={size} height={size} viewBox={trazos.viewBox}>
      {trazos.paths.map((d, i) => (
        <Path key={i} d={d} {...pintura} />
      ))}
    </Svg>
  );
}
