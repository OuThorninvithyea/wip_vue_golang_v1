import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useHelpfulMemberRightSidebar(){
    const helpfulData = ref({});
    const loading = ref(false);
    const error = ref(null);

    const fetchHelpfulMember = async() => {
        loading.value = true;
        try {
            const response = await api.get('/getHelpfulMemberRightSidebar');
            helpfulData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchHelpfulMember();
    });
    return {helpfulData, loading, error};
}
