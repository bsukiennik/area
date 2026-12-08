import { Link, useRouter } from 'expo-router';
import { useState } from 'react';
import {
  ActivityIndicator,
  KeyboardAvoidingView,
  Platform,
  SafeAreaView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';

import { ApiError, register } from '../lib/api';
import { setSession } from '../lib/auth';
import { shared } from '../styles/common';
import { colors } from '../styles/colors';

export default function Register() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const rules = [
    { label: 'More than 8 characters', met: password.length > 8 },
    { label: 'At least 1 capital letter', met: /[A-Z]/.test(password) },
    { label: 'At least 1 number', met: /[0-9]/.test(password) },
    { label: 'At least 1 special character', met: /[^A-Za-z0-9]/.test(password) },
  ];
  const isValid = rules.every((rule) => rule.met);

  async function handleRegister() {
    if (submitting || !isValid) {
      return;
    }
    if (!email.trim()) {
      setError('Enter your email address.');
      return;
    }

    setSubmitting(true);
    setError(null);
    try {
      const response = await register({ email: email.trim(), password });
      setSession(response);
      router.replace({ pathname: '/home', params: { registered: '1' } });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Registration failed. Please try again.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <SafeAreaView style={[shared.screen, shared.formScreen]}>
      <KeyboardAvoidingView
        style={shared.centered}
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      >
        <View style={shared.form}>
          <Text style={shared.title}>Create account</Text>

          <View style={shared.field}>
            <Text style={shared.label}>Email</Text>
            <TextInput
              style={shared.input}
              value={email}
              onChangeText={setEmail}
              placeholder="yo@gurt.com"
              placeholderTextColor={colors.gray}
              keyboardType="email-address"
              autoCapitalize="none"
              autoCorrect={false}
              autoComplete="email"
            />
          </View>

          <View style={shared.field}>
            <Text style={shared.label}>Password</Text>
            <TextInput
              style={shared.input}
              value={password}
              onChangeText={setPassword}
              placeholder="••••••••"
              placeholderTextColor={colors.gray}
              secureTextEntry
              autoCapitalize="none"
              autoComplete="new-password"
            />
          </View>

          <View style={styles.rules}>
            {rules.map((rule) => (
              <View key={rule.label} style={styles.rule}>
                <View style={[styles.dot, rule.met && styles.dotMet]} />
                <Text style={[styles.ruleText, rule.met && styles.ruleTextMet]}>
                  {rule.label}
                </Text>
              </View>
            ))}
          </View>

          {error ? (
            <Text style={shared.errorText}>{error}</Text>
          ) : !isValid ? (
            <Text style={shared.errorText}>
              Your password does not meet all the requirements above.
            </Text>
          ) : null}

          <TouchableOpacity
            style={[
              shared.primaryButton,
              shared.primaryButtonSpacing,
              (!isValid || submitting) && styles.primaryButtonDisabled,
            ]}
            activeOpacity={0.8}
            disabled={!isValid || submitting}
            onPress={handleRegister}
          >
            {submitting ? (
              <ActivityIndicator color={colors.white} />
            ) : (
              <Text style={shared.primaryButtonText}>Register</Text>
            )}
          </TouchableOpacity>
        </View>
      </KeyboardAvoidingView>

      <Link href="/" style={shared.back}>
        <Text style={shared.backText}>Back</Text>
      </Link>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  primaryButtonDisabled: {
    opacity: 0.3,
  },
  rules: {
    gap: 10,
  },
  rule: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
  },
  dot: {
    width: 10,
    height: 10,
    borderRadius: 5,
    borderWidth: 1.5,
    borderColor: colors.gray,
  },
  dotMet: {
    backgroundColor: colors.black,
    borderColor: colors.black,
  },
  ruleText: {
    fontSize: 14,
    color: colors.gray,
  },
  ruleTextMet: {
    color: colors.black,
    fontWeight: '600',
  },
});
