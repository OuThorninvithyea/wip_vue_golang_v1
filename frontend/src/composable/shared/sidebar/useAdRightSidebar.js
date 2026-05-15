import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useAdRightsidebar() {
    const adRightSidebarData = ref(null);
    const loading = ref(false);
    const error = ref(null);


    const fetchAdRightSidebar = async() => {
        loading.value = true;

        try {
            const repsonse = await api.get('/getAdRightSidebar');
            adRightSidebarData.value = repsonse.data;
        
        } catch (err) {
            error.value = err.message
        } finally {
            loading.value = false;
        }
    };


    onMounted(() => {
        fetchAdRightSidebar();
    });

    return {adRightSidebarData, loading , error}
}