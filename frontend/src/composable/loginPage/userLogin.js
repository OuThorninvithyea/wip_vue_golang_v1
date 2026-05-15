import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useLoginPage() {
    const loginData = ref(null)
    const loading = ref(false)
    const error = ref(null)

    const fetchLoginPage = async () => {
        loading.value = true;
        try {
            const response = await api.get("/login");
            loginData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchLoginPage();
    })

    return { loginData, loading, error }
}