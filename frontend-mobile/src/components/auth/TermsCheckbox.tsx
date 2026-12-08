import { Pressable, StyleSheet, Text, View } from 'react-native';
import { colors } from '@/theme/colors';
import { fontFamily } from '@/theme/typography';

type Props = {
  checked: boolean;
  onChange: (checked: boolean) => void;
  onPressTerms: () => void;
  onPressPrivacy: () => void;
};

export function TermsCheckbox({ checked, onChange, onPressTerms, onPressPrivacy }: Props) {
  return (
    <View style={styles.row}>
      <Pressable
        style={styles.checkbox}
        onPress={() => onChange(!checked)}
        accessibilityRole='checkbox'
        accessibilityState={{ checked }}
        accessibilityLabel='Acepto los documentos legales'
      >
        <View style={[styles.box, checked && styles.boxChecked]} />
      </Pressable>

      <Text style={styles.label}>
        Acepto los{' '}
        <Text
          style={styles.link}
          onPress={onPressTerms}
          accessibilityRole='link'
        >
          Terminos de servicio
        </Text>
        {' '}y el{' '}
        <Text
          style={styles.link}
          onPress={onPressPrivacy}
          accessibilityRole='link'
        >
          Aviso de privacidad
        </Text>
        {' '}de CimAlert.
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  row: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    gap: 12,
  },
  checkbox: {
    paddingTop: 2,
  },
  box: {
    width: 22,
    height: 22,
    borderRadius: 6,
    borderWidth: 1.5,
    borderColor: colors.checkboxBorder,
    marginTop: 2,
  },
  boxChecked: {
    backgroundColor: colors.primary,
    borderColor: colors.primary,
  },
  label: {
    flex: 1,
    fontFamily: fontFamily.regular,
    fontSize: 13,
    lineHeight: 18,
    color: colors.textMuted,
  },
  link: {
    color: colors.primary,
    textDecorationLine: 'underline',
  },
});
