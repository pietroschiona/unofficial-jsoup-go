import org.jsoup.Jsoup;
import org.jsoup.nodes.Document;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Paths;

/** Seam: un file HTML su argv[1], il serializzato su stdout, nessun byte aggiunto. */
public final class Demo {
    public static void main(String[] args) throws IOException {
        if (args.length != 1) {
            System.err.println("uso: Demo <input.html>");
            System.exit(2);
        }
        String html = new String(Files.readAllBytes(Paths.get(args[0])), StandardCharsets.UTF_8);
        Document doc = Jsoup.parse(html);
        doc.outputSettings().prettyPrint(false);
        System.out.write(doc.outerHtml().getBytes(StandardCharsets.UTF_8));
        System.out.flush();
    }
}
