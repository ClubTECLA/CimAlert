import { Pressable, StyleSheet, Text } from 'react-native';
import { colors } from '@/theme/colors';
import { fontFamily } from '@/theme/typography';
import { GoogleIcon } from '../icons/GoogleIcon';

type Props = {
  onPress: () => void;
  /** Mientras se inicia sesión (con Google o con el formulario) no se puede volver a tocar. */
  disabled?: boolean;
};

/** Botón "Continuar con Google": quien lo usa abre el selector de cuentas y manda el token al backend. */
export function GoogleButton({ onPress, disabled }: Props) {
  return (
    <Pressable
      onPress={onPress}
      disabled={disabled}
      accessibilityRole="button"
      accessibilityState={{ disabled: !!disabled }}
      style={({ pressed }) => [styles.button, pressed && styles.pressed, disabled && styles.disabled]}
    >
      <GoogleIcon />
      <Text style={styles.label}>Continuar con Google</Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  button: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: 10,
    height: 56,
    width: '100%',
    borderRadius: 28,
    backgroundColor: colors.white,
    borderWidth: 1,
    borderColor: colors.inputBorder,
  },
  pressed: {
    opacity: 0.7,
  },
  disabled: {
    opacity: 0.5,
  },
  label: {
    fontFamily: fontFamily.semiBold,
    fontSize: 15,
    color: colors.textBody,
  },
});
