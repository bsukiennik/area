import { Link, useRouter } from 'expo-router';
import { useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  SafeAreaView,
  StyleSheet,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';

import { shared } from '../styles/common';

export default function Register() {
  const router = useRouter();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');

  return (
    <SafeAreaView style={[shared.screen, styles.container]}>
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
              placeholder="you@example.com"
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
              autoComplete="new-password"
            />
          </View>

          <TouchableOpacity
            style={[shared.primaryButton, styles.primaryButton]}
            activeOpacity={0.8}
            onPress={() =>
              router.replace({ pathname: '/home', params: { registered: '1' } })
            }
          >
            <Text style={shared.primaryButtonText}>Register</Text>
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
});
