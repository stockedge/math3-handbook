---
title: 概要
---

- $S$ のフィルターは、$S$ を含み、$\emptyset$ を省略し、スーパーセットと有限交差 (@def:club-filter) で閉じられるサブセットのファミリーです。主要なフィルター $\langle A \rangle$ (@def:club-principal) はすべて有限セット上のフィルターであるため、$n$ ポイントは $2^n - 1$ フィルターを保持します。有限集合はフレシェ フィルター (@def:club-frechet) を形成します。理想はフィルターのデュアル (@def:club-ideal) です。
- 限外フィルターには、各セットまたはその補数 (@def:club-ultrafilter) が含まれます。これは、最大フィルター、またはそれに含まれる各結合の一部を含むフィルター (@prop:club-ultrafilter-char) と同じです。限外フィルターは、有限セット (@prop:club-finite-principal) が含まれる場合にのみ主要です。
- 選択公理を使用すると、Zorn の補題 (@thm:club-ultrafilter-exists) により、各フィルターはウルトラフィルターに拡張されます。したがって、$\omega$ には非プリンシパル限外フィルターが存在しますが、証明にはそれらにどのセットが含まれているかが示されていません。
- $\omega$ の限外フィルターに沿って、各有界シーケンスには厳密に 1 つの制限 (@ex:club-ultralimit) があります。非主限外フィルタはラムジーのペア定理 (@thm:club-ramsey) の短い証明を与え、限外フィルタは超積を構築します (セクション 9.3)。
- 通常の不可算 $\kappa$ では、クラブは閉じた無制限の集合 (@def:club-club) です。クラブ内で出会うクラブは $\kappa$ よりも少なく、クラブを含むセットはクラブ フィルター (@thm:club-club-filter) を形成します。通常機能の範囲と固定点はクラブ(@prop:club-fixed-points)です。
- $\kappa$ クラブの対角の交差点はクラブ (@def:club-diagonal-intersection、@prop:club-diagonal) です。各クラブ（@def:club-stationary）に合わせた据え置きセット。共同ファイナリティの順序数 $\omega$ は、クラブ (@prop:club-cof-omega-stationary) ではない $\omega_2$ の固定集合を形成します。
- Fodor の補題: 定常集合上の回帰関数は定常サブセット上では一定です (@def:club-regressive、@thm:club-fodor)。
- ウラムの定理: $\omega_1$ 上の非主限外フィルターは可算交差の下で閉じられないため、$\omega_1$ のすべてのサブセット上の値 $0$ および $1$ を持つメジャーは点 (@thm:club-ulam) で消えません。証明には Ulam 行列が使用されます。
- Mathlib には `Filter`、`Ultrafilter`、`Filter.cofinite`、`Filter.hyperfilter`、`IsClub`、`IsStationary` があり、Fodor の補題は `exists_isStationary_preimage_singleton` です。
