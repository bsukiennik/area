import { Link } from 'expo-router';
import { SafeAreaView, StyleSheet, Text, TouchableOpacity, View } from 'react-native';

import { shared } from '../styles/common';

export default function Index() {
  return (
    <SafeAreaView style={[shared.screen, styles.container]}>
      <View style={shared.centered}>
        <Text style={shared.brand}>AREA</Text>
      </View>

      <View style={styles.actions}>
        <Link href="/login" asChild>
          <TouchableOpacity style={shared.primaryButton} activeOpacity={0.8}>
            <Text style={shared.primaryButtonText}>Log in</Text>
          </TouchableOpacity>
        </Link>

        <Link href="/register" asChild>
          <TouchableOpacity style={shared.secondaryButton} activeOpacity={0.8}>
            <Text style={shared.secondaryButtonText}>Create account</Text>
          </TouchableOpacity>
        </Link>
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    paddingHorizontal: 28,
    paddingBottom: 40,
    justifyContent: 'space-between',
  },
  tagline: {
    marginTop: 16,
    letterSpacing: 0.5,
  },
  actions: {
    gap: 14,
  },
});
