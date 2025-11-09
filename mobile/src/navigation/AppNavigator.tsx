import { createNativeStackNavigator } from '@react-navigation/native-stack';
import { EmailLoginScreen } from '../screens/auth/EmailLoginScreen';
import { HomeScreen } from '../screens/dashboard/HomeScreen';
import { WelcomeScreen } from '../screens/onboarding/WelcomeScreen';

export type RootStackParamList = {
  Welcome: undefined;
  Login: undefined;
  Home: undefined;
};

const Stack = createNativeStackNavigator<RootStackParamList>();

export function AppNavigator() {
  return (
    <Stack.Navigator initialRouteName="Welcome">
      <Stack.Screen
        name="Welcome"
        component={WelcomeScreen}
        options={{ headerShown: false }}
      />
      <Stack.Screen
        name="Login"
        component={EmailLoginScreen}
        options={{ title: 'Sign In' }}
      />
      <Stack.Screen
        name="Home"
        component={HomeScreen}
        options={{ title: 'Dashboard', headerBackVisible: false }}
      />
    </Stack.Navigator>
  );
}

