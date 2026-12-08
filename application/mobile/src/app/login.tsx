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

import { ApiError, login } from '../lib/api';
import { setSession } from '../lib/auth';
import { shared } from '../styles/common';
import { colors } from '../styles/colors';

export default function Login() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleLogin() {
    if (submitting) {
      return;
    }
    if (!email.trim() || !password) {
      setError('Enter your email and password.');
      return;
    }

    setSubmitting(true);
    setError(null);
    try {
      const response = await login({ email: email.trim(), password });
      setSession(response);
      router.replace('/home');
    } catch (err) {
      setError(err instanceof ApiError ? err.message : 'Login failed. Please try again.');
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
          <Text style={shared.title}>Log in</Text>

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
              autoComplete="password"
            />
          </View>

          {error ? <Text style={shared.errorText}>{error}</Text> : null}

          <TouchableOpacity
            style={[
              shared.primaryButton,
              shared.primaryButtonSpacing,
              submitting && styles.primaryButtonDisabled,
            ]}
            activeOpacity={0.8}
            disabled={submitting}
            onPress={handleLogin}
          >
            {submitting ? (
              <ActivityIndicator color={colors.white} />
            ) : (
              <Text style={shared.primaryButtonText}>Login</Text>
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
    opacity: 0.6,
  },
});
