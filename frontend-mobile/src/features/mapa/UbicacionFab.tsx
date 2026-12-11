import { ActivityIndicator, Pressable, StyleSheet } from 'react-native';
import { NavegacionIcon } from '@/components/icons/NavegacionIcon';
import { colors } from '@/theme/colors';

interface UbicacionFabProps {
  onPress: () => void;
  /** Mientras se obtiene la posición del GPS. */
  cargando?: boolean;
  /** true mientras la cámara sigue al usuario. */
  siguiendo?: boolean;
}

/** Botón "ir a mi ubicación" (Figma 10 · ubicacion-actual): círculo blanco de 49 px. */
export function UbicacionFab({ onPress, cargando = false, siguiendo = false }: UbicacionFabProps) {
  return (
    <Pressable
      onPress={onPress}
      disabled={cargando}
      accessibilityRole="button"
      accessibilityLabel="Ir a mi ubicación"
      accessibilityState={{ selected: siguiendo }}
      style={({ pressed }) => [styles.button, siguiendo && styles.activo, pressed && styles.pressed]}
    >
      {cargando ? (
        <ActivityIndicator size="small" color={siguiendo ? colors.white : colors.brand} />
      ) : (
        <NavegacionIcon color={siguiendo ? colors.white : undefined} />
      )}
    </Pressable>
  );
}

const styles = StyleSheet.create({
  button: {
    width: 49,
    height: 49,
    borderRadius: 25,
    backgroundColor: colors.white,
    alignItems: 'center',
    justifyContent: 'center',
    elevation: 4,
    shadowColor: '#000',
    shadowOpacity: 0.25,
    shadowRadius: 2.8,
    shadowOffset: { width: 0, height: 0 },
  },
  activo: {
    backgroundColor: colors.brand,
  },
  pressed: {
    opacity: 0.85,
  },
});
