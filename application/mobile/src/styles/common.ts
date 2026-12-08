import { StyleSheet } from 'react-native';

import { colors } from './colors';

export const shared = StyleSheet.create({
  screen: {
    flex: 1,
    backgroundColor: colors.white,
  },
  centered: {
    flex: 1,
    alignItems: 'center',
    justifyContent: 'center',
  },
  brand: {
    fontSize: 56,
    fontWeight: '700',
    letterSpacing: 8,
    color: colors.black,
  },
  title: {
    fontSize: 32,
    fontWeight: '700',
    color: colors.black,
  },
  form: {
    width: '100%',
    gap: 32,
  },
  field: {
    gap: 10,
  },
  label: {
    fontSize: 13,
    fontWeight: '600',
    color: colors.black,
    letterSpacing: 0.5,
    textTransform: 'uppercase',
  },
  input: {
    backgroundColor: colors.white,
    borderWidth: 1.5,
    borderColor: colors.black,
    borderRadius: 12,
    paddingHorizontal: 18,
    paddingVertical: 18,
    fontSize: 16,
    color: colors.black,
  },
  primaryButton: {
    backgroundColor: colors.black,
    borderRadius: 12,
    paddingVertical: 18,
    alignItems: 'center',
  },
  primaryButtonText: {
    color: colors.white,
    fontSize: 16,
    fontWeight: '600',
    letterSpacing: 0.5,
  },
  secondaryButton: {
    backgroundColor: colors.white,
    borderWidth: 1.5,
    borderColor: colors.black,
    borderRadius: 12,
    paddingVertical: 18,
    alignItems: 'center',
  },
  secondaryButtonText: {
    color: colors.black,
    fontSize: 16,
    fontWeight: '600',
    letterSpacing: 0.5,
  },
  back: {
    alignSelf: 'center',
    paddingVertical: 16,
  },
  backText: {
    fontSize: 16,
    color: colors.muted,
  },
  overlay: {
    flex: 1,
    backgroundColor: colors.overlay,
    alignItems: 'center',
    justifyContent: 'center',
    paddingHorizontal: 28,
  },
  popup: {
    width: '100%',
    backgroundColor: colors.white,
    borderRadius: 16,
    padding: 24,
    gap: 12,
  },
  popupTitle: {
    fontSize: 22,
    fontWeight: '700',
    color: colors.black,
  },
  popupMessage: {
    fontSize: 15,
    color: colors.muted,
    lineHeight: 22,
  },
  formScreen: {
    paddingHorizontal: 28,
    paddingBottom: 24,
  },
  primaryButtonSpacing: {
    marginTop: 8,
  },
  errorText: {
    fontSize: 13,
    color: colors.error,
    textAlign: 'center',
    marginBottom: -20,
  },
});
