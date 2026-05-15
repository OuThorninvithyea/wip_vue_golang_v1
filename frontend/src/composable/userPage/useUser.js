import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useUser() {
    const userData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchUser = async () => {
        loading.value = true;
        try {
            const response = await api.get("/user");
            userData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchUser();
    });

    return { userData, loading, error };
}
