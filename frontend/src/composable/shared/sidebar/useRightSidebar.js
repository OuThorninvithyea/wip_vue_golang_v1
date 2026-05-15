import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useRigthSidebar(){
    const rightSidebarData = ref ([]);
    const loading = ref(false);
    const error = ref(null);

    const fetchSidebar = async() => {
        loading.value = true;
        try {
            const response = await api.get('/getRightsidebar');
            rightSidebarData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchSidebar();
});
    return {rightSidebarData, loading, error};

}