---
title: 演習
---

::: exercise exr:cutel-swap {level=1}
$(p \vee q) \wedge r \Rightarrow r \wedge (q \vee p)$ の LJ の導出を手動で求めます。このシーケンスの導出の最後のルールとなるのはどのルールですか? `seq -prove` で導出を確認してください。
:::

::: exercise exr:cutel-last-rule {level=1}
後続ごとに、この形式の結論を持つ LJ の規則をそれぞれの主公式とともにリストし、その派生を終了できる規則を言います。

1. $p \wedge q \Rightarrow p \vee q$
2. $p \to q, p \Rightarrow q$
3. $\bot \Rightarrow p \wedge q$
:::

::: exercise exr:cutel-cut-formula {level=1}
コマンド `seq -cut "(λx:p → p.x) (λy:p.y)"` は、1 カットで派生を印刷します。実行せずに、@thm:cutel-translation の証明によって、カット式が何であるか、そしてその理由を述べてください。このカットの削除は第 2 章のどの削減ステップに一致しますか?
:::

::: exercise exr:cutel-translate {level=2}
@thm:cutel-translation の証明によって、用語 $\lambda x{:}q \to r.\lambda y{:}p \wedge q.x\,(\operatorname{snd} y)$ を LJ の導出に翻訳します。何カットありますか？次に、その用語を派生したものから読み返します。 `seq -cut`で両方をチェックしてください。
:::

::: exercise exr:cutel-eliminate-hand {level=2}
$\lambda x{:}p.\operatorname{fst}\langle x, x \rangle$ という用語は、$p \wedge p$ 上で、2 つの公理を介した $\mathrm{R}{\wedge}$ による $p \Rightarrow p \wedge p$ の導出と、公理 $p, p, p \Rightarrow p$ を介した $\mathrm{L}{\wedge}$ による $p, p \wedge p \Rightarrow p$ の導出との間の 1 カットの導出を意味します。 @lem:cutel-cutのプルーフのケースを使ってカットを手作業で取り除きます。各ステップのケースに名前を付け、ステップを数え、結果を示します。 `seq -cut "λx:p.fst ⟨x, x⟩"`と比較してください。
:::

::: exercise exr:cutel-not-invertible {level=2}
1. G4ip の $\mathrm{L}{\to}{\to}$ の左前提が結論によって決定されないことを示します。左前提 $\Gamma, B \to E \Rightarrow A \to B$ が導出できない、G4ip で導出可能な後続の $\Gamma, (A \to B) \to E \Rightarrow C$ を見つけます。両方で `seq -prove` を使用します。
2. なぜ @alg:cutel-g4ip はまだシークエントの派生を見つけているのですか?
:::

::: exercise exr:cutel-interpolant {level=2}
補間子を手動で見つけて、`seq -interpolate` で確認します。

1. $p \wedge (p \to q) \mid q \to r \wedge s \Rightarrow r$。
2. $p \wedge q \mid \; \Rightarrow q \vee r$。
3. $p \Rightarrow q \to q$ には補間関数があり、そのすべての補間関数にはアトムがないことを示します。 1つあげてください。
:::

::: exercise exr:cutel-de-morgan {level=2 compute=true}
ド・モルガンの 4 つの法則 $\neg(p \vee q) \to \neg p \wedge \neg q$、$\neg p \wedge \neg q \to \neg(p \vee q)$、$\neg p \vee \neg q \to \neg(p \wedge q)$、$\neg(p \wedge q) \to \neg p \vee \neg q$ に `seq -prove` を使用します。それはどれに由来しますか？失敗した分岐については、失敗した分岐を読み、それを使用して、なぜ法則に直観的な証明がないのかを説明します。次に、LK で `seq -lk` を使用して同じ法則を導出します。
:::

::: exercise exr:cutel-growth-g4ip {level=2 compute=true}
@sec:cutel-hauptsatz の表の最後の列には、G4ip が $\Gamma_n \Rightarrow q_n$ に対して検出した導出のサイズ $g_n$ が示されています。 `seq -growth 12` を実行し、$n \geq 1$ を使用して $g_n$ の閉じた形式を見つけて、すべての値を確認します。 $10 \cdot 2^n - 9$ の @prop:cutel-growth とその成長を比較してください。
:::

::: exercise exr:cutel-lean-term {level=2 lean=true}
Lean with Mathlib で、$\neg\neg(\neg\neg A \to A)$ (式 16/20) を `itauto` で証明し、その公理を出力します。次に、それに対する証明項を手書きし、同様に `#print axioms` で確認します。式 20、$((A \to B) \to B) \to (B \to A) \to A$ で `itauto` を実行し、失敗する理由を述べます。
:::

::: lean exr:cutel-lean-term
:::

::: exercise exr:cutel-lk-tautology {level=2}
1. @alg:cutel-lk を使用して、LK の $(p \to q) \vee (q \to p)$ を手動で導出します。 `seq -lk`で確認してください。
2. LJ が導出していないことを `seq -prove` と @prop:cutel-disjunction で示します。
:::

::: exercise exr:cutel-admissible-proof {level=3}
1. @prop:cutel-inversion の 2 ～ 5 を証明してください。
2. @thm:cutel-admissible の証明では、$A$ のコピーに作用しない最後のルールのケースが 1 文で完了しました。 $\Gamma$ の式に基づいて動作する $\mathrm{L}{\to}$ と、$\mathrm{R}{\to}$ について書き出します。
3. LJ では、右辺の式の弱化と縮小は意味がありません。なぜ？
:::

::: exercise exr:cutel-hauptsatz-cases {level=3}
@lem:cutel-cut の証明では、これらのケースを完全に書き出し、新しいカットごとに、ペア $(|D|, h(d_1) + h(d_2))$ がダウンすることを確認します。

1. ケース 1、$d_1$ が $\mathrm{L}{\to}$ で終わる。
2. ケース 2。$\Gamma$ の式で、$d_2$ が $\mathrm{L}{\to}$ で終わる。
3. ケース 3、$D = A \vee B$。
:::

::: exercise exr:cutel-interpolation-proof {level=3}
1. @thm:cutel-interpolation の証明では、パート 2 の $\mathrm{L}{\vee}$ と $\mathrm{L}{\to}$ の場合の $I$ の原子の条件を確認します。
2. パート 1 の $A \to B$ 上の $\mathrm{L}{\to}$ の場合、証明は左の前提を逆に分割します。分割を維持すると何が問題になるでしょうか?
3. 定理を使用して、LJ で $A \Rightarrow B$ が導出可能で、$A$ と $B$ に共通の原子がない場合、$A \Rightarrow \bot$ または $\Rightarrow B$ が導出可能であることを示します。
:::

::: exercise exr:cutel-g4ip-terminates {level=3}
1. $\wedge$ に重み $w(A \wedge B) = w(A) + w(B) + 1$ を与えます。それでは、G4ip のどのルールがその結論と同等以上の前提を持っているのでしょうか?
2. シークエントの重みの合計が $\mathrm{L}{\vee}{\to}$ 未満に増加する可能性があることを示します。 @thm:cutel-g4ip-terminates の証明で合計ではなくマルチセットが使用されるのはなぜですか?
3. LJ のルール $\mathrm{L}{\to}$ では重みが小さくならないことを @fig:cutel-loop の列で示します。
:::

::: exercise exr:cutel-gentzen1935 {level=4 source=gentzen1935}
ゲンツェンの LJ は原則として収縮があります。彼はカットの許容性を直接証明したのではなく、彼が「ミックス」と呼んだルールの許容性を証明した。 $\Gamma \Rightarrow D$ と $\Delta \Rightarrow C$ ($D$ が $\Delta$ 内にある) から、ミックスは $\Gamma, \Delta^* \Rightarrow C$ を与えます。ここで、$\Delta^*$ は、$D$ のすべてのコピーが削除された $\Delta$ です。

1. 原則として短縮を伴う計算では、カットの正しい前提を $D$ の 2 つのコピーの短縮で終了させます。カットを収縮の上に押し込み、@lem:cutel-cut の尺度​​が下がらないことを示します。
2. ミックスにはそのような問題がないことを示します。右の前提が $D$ の短縮形で終わるミックスは、右下の前提を持つミックスになります。
3. 弱化と収縮の存在下で、カットとミックスが相互に誘導されることを示します。
4. 私たちの LJ には収縮ルールはありません。 @sec:cutel-structural のどの結果が証明のミックスの代わりになりますか?
:::

::: exercise exr:cutel-dyckhoff1992 {level=4 source=dyckhoff1992}
LJ のルール $\mathrm{L}{\to}$ は、左の前提が $A \to B$ を維持するため、ループします。 LJ$^-$ を LJ とし、$\mathrm{L}{\to}$ を次のように置き換えます。
$$ \dfrac{\Gamma \Rightarrow A \qquad \Gamma, B \Rightarrow C}{\Gamma, A \to B \Rightarrow C}. $$

1. LJ$^-$ 内のすべての検索が停止することを示します。
2. LJ$^-$ は、LJ が導出する $\Rightarrow \neg\neg(p \vee \neg p)$ を導出しないことを示します。
3. G4ipの$\Rightarrow \neg\neg(p \vee \neg p)$を手動で導出し、`seq -prove`と比較します。 $\neg(p \vee \neg p)$ の 2 番目の使用が LJ で行う作業は、G4ip のどのルールによって行われますか?
:::
