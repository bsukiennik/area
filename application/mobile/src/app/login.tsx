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
    <SafeAreaView style={[shared.screen, styles.container]}>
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
              placeholderTextColor="#9b9b9b"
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
              placeholderTextColor="#9b9b9b"
              secureTextEntry
              autoCapitalize="none"
              autoComplete="password"
            />
          </View>

          {error ? <Text style={styles.errorText}>{error}</Text> : null}

          <TouchableOpacity
            style={[
              shared.primaryButton,
              styles.primaryButton,
              submitting && styles.primaryButtonDisabled,
            ]}
            activeOpacity={0.8}
            disabled={submitting}
            onPress={handleLogin}
          >
            {submitting ? (
              <ActivityIndicator color="#ffffff" />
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
  container: {
    paddingHorizontal: 28,
    paddingBottom: 24,
  },
  primaryButton: {
    marginTop: 8,
  },
  primaryButtonDisabled: {
    opacity: 0.6,
  },
  errorText: {
    color: '#d00000',
    fontSize: 14,
    textAlign: 'center',
    marginBottom: -20,
  },
});
